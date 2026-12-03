package ec2

import (
	"cmp"
	"context"
	"fmt"
	"slices"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	ec2types "github.com/aws/aws-sdk-go-v2/service/ec2/types"
	ec2service "github.com/newstack-cloud/bluelink-provider-aws/services/ec2/service"
	"github.com/newstack-cloud/bluelink/libs/blueprint/core"
	"github.com/newstack-cloud/bluelink/libs/blueprint/provider"
	"github.com/newstack-cloud/bluelink/libs/blueprint/schema"
	"github.com/newstack-cloud/bluelink/libs/plugin-framework/sdk/pluginutils"
	"github.com/newstack-cloud/bluelink/libs/plugin-framework/sdk/providerv1"
)

// DefaultVpcDataSource returns a data source implementation that looks up the default VPC
// of a region and its default subnets.
func DefaultVpcDataSource(
	ec2ServiceFactory pluginutils.ServiceFactory[*aws.Config, ec2service.Service],
	awsConfigStore pluginutils.ServiceConfigStore[*aws.Config],
) provider.DataSource {
	fetcher := &defaultVpcDataSourceFetcher{
		ec2ServiceFactory: ec2ServiceFactory,
		awsConfigStore:    awsConfigStore,
	}

	bundledExample, _ := examples.ReadFile("examples/datasources/default_vpc.md")

	return &providerv1.DataSourceDefinition{
		Type:             "aws/ec2/defaultVpc",
		Label:            "AWS EC2 Default VPC",
		PlainTextSummary: "A data source for retrieving the default VPC of a region and its default subnets.",
		FormattedDescription: "The data source type used to look up the " +
			"[default VPC](https://docs.aws.amazon.com/vpc/latest/userguide/default-vpc.html) of a region " +
			"and its default subnets. The subnet IDs and availability zones are sorted by availability " +
			"zone name, so that `subnetIds[i]` is in `availabilityZones[i]`. " +
			"Fetching fails when the region has no default VPC, or when the default VPC has no default subnets.",
		Fields:           defaultVpcDataSourceSchema(),
		FetchFunc:        fetcher.Fetch,
		MarkdownExamples: []string{string(bundledExample)},
		FilterFields: map[string]*provider.DataSourceFilterSchema{
			"region": {
				Type: provider.DataSourceFilterSearchValueTypeString,
				Description: "The AWS region to look up the default VPC in. Blueprints must set it, " +
					"because it is the only filter and every data source needs one.",
				SupportedOperators: []schema.DataSourceFilterOperator{
					schema.DataSourceFilterOperatorEquals,
				},
			},
		},
	}
}

type defaultVpcDataSourceFetcher struct {
	ec2ServiceFactory pluginutils.ServiceFactory[*aws.Config, ec2service.Service]
	awsConfigStore    pluginutils.ServiceConfigStore[*aws.Config]
}

func (f *defaultVpcDataSourceFetcher) getEC2Service(
	ctx context.Context,
	input *provider.DataSourceFetchInput,
) (ec2service.Service, *aws.Config, error) {
	meta := map[string]*core.MappingNode{
		"region": pluginutils.ExtractMatchFromFilters(
			input.DataSourceWithResolvedSubs.Filter,
			"region",
		),
	}
	awsConfig, err := f.awsConfigStore.FromProviderContext(ctx, input.ProviderContext, meta)
	if err != nil {
		return nil, nil, err
	}
	return f.ec2ServiceFactory(awsConfig, input.ProviderContext), awsConfig, nil
}

func (f *defaultVpcDataSourceFetcher) Fetch(
	ctx context.Context,
	input *provider.DataSourceFetchInput,
) (*provider.DataSourceFetchOutput, error) {
	service, awsConfig, err := f.getEC2Service(ctx, input)
	if err != nil {
		return nil, err
	}
	region := awsConfig.Region

	vpcsOutput, err := service.DescribeVpcs(ctx, &ec2.DescribeVpcsInput{
		Filters: []ec2types.Filter{
			{Name: aws.String("is-default"), Values: []string{"true"}},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to look up the default VPC in region %q: %w", region, err)
	}
	if len(vpcsOutput.Vpcs) == 0 {
		return nil, fmt.Errorf("region %q has no default VPC", region)
	}
	// AWS allows at most one default VPC per region.
	vpc := vpcsOutput.Vpcs[0]
	vpcID := aws.ToString(vpc.VpcId)

	subnets, err := describeDefaultSubnets(ctx, service, vpcID)
	if err != nil {
		return nil, fmt.Errorf(
			"failed to look up the default subnets of default VPC %q in region %q: %w",
			vpcID,
			region,
			err,
		)
	}
	if len(subnets) == 0 {
		return nil, fmt.Errorf("default VPC %q in region %q has no default subnets", vpcID, region)
	}

	return &provider.DataSourceFetchOutput{
		Data: defaultVpcData(vpc, subnets),
	}, nil
}

// Every page is read in case DescribeSubnets pages its results, then the subnets are sorted
// so the exported lists don't depend on the API's order.
func describeDefaultSubnets(
	ctx context.Context,
	service ec2service.Service,
	vpcID string,
) ([]ec2types.Subnet, error) {
	paginator := ec2.NewDescribeSubnetsPaginator(service, &ec2.DescribeSubnetsInput{
		Filters: []ec2types.Filter{
			{Name: aws.String("vpc-id"), Values: []string{vpcID}},
			{Name: aws.String("default-for-az"), Values: []string{"true"}},
		},
	})

	subnets := []ec2types.Subnet{}
	for paginator.HasMorePages() {
		page, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		subnets = append(subnets, page.Subnets...)
	}

	slices.SortFunc(subnets, func(a, b ec2types.Subnet) int {
		return cmp.Or(
			cmp.Compare(aws.ToString(a.AvailabilityZone), aws.ToString(b.AvailabilityZone)),
			cmp.Compare(aws.ToString(a.SubnetId), aws.ToString(b.SubnetId)),
		)
	})
	return subnets, nil
}

func defaultVpcData(vpc ec2types.Vpc, subnets []ec2types.Subnet) map[string]*core.MappingNode {
	subnetIDs := make([]string, 0, len(subnets))
	availabilityZones := make([]string, 0, len(subnets))
	for _, subnet := range subnets {
		subnetIDs = append(subnetIDs, aws.ToString(subnet.SubnetId))
		availabilityZones = append(availabilityZones, aws.ToString(subnet.AvailabilityZone))
	}

	return map[string]*core.MappingNode{
		"vpcId":             core.MappingNodeFromString(aws.ToString(vpc.VpcId)),
		"cidrBlock":         core.MappingNodeFromString(aws.ToString(vpc.CidrBlock)),
		"subnetIds":         core.MappingNodeFromStringSlice(subnetIDs),
		"availabilityZones": core.MappingNodeFromStringSlice(availabilityZones),
	}
}
