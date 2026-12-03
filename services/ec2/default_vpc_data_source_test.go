//go:build unit

package ec2

import (
	"context"
	"errors"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	ec2types "github.com/aws/aws-sdk-go-v2/service/ec2/types"
	"github.com/newstack-cloud/bluelink-provider-aws/internal/testutils"
	ec2mock "github.com/newstack-cloud/bluelink-provider-aws/internal/testutils/ec2_mock"
	ec2service "github.com/newstack-cloud/bluelink-provider-aws/services/ec2/service"
	"github.com/newstack-cloud/bluelink-provider-aws/utils"
	"github.com/newstack-cloud/bluelink/libs/blueprint/core"
	"github.com/newstack-cloud/bluelink/libs/blueprint/provider"
	"github.com/newstack-cloud/bluelink/libs/plugin-framework/sdk/plugintestutils"
	"github.com/newstack-cloud/bluelink/libs/plugin-framework/sdk/pluginutils"
	"github.com/stretchr/testify/suite"
)

const (
	testProviderRegion = "us-west-2"
	testFilterRegion   = "eu-west-1"
	testDefaultVpcID   = "vpc-0default"
	testDefaultVpcCIDR = "172.31.0.0/16"
)

var (
	errTestDescribeVpcs    = errors.New("failed to describe VPCs")
	errTestDescribeSubnets = errors.New("failed to describe subnets")
)

type DefaultVpcDataSourceSuite struct {
	suite.Suite
}

type defaultVpcFetchTestCase struct {
	Name    string
	Service *ec2mock.Ec2ServiceMock
	Filter  *provider.ResolvedDataSourceFilters
	// The region of the AWS config the service was created with, unchecked when empty.
	ExpectedRegion string
	ExpectedData   map[string]*core.MappingNode
	// The full error message, empty when no error is expected.
	ExpectedErrorMessage string
	AssertCalls          func(s *suite.Suite, service *ec2mock.Ec2ServiceMock)
}

func (s *DefaultVpcDataSourceSuite) Test_fetch() {
	providerCtx := plugintestutils.NewTestProviderContext(
		"aws",
		map[string]*core.ScalarValue{
			"region": core.ScalarFromString(testProviderRegion),
		},
		map[string]*core.ScalarValue{
			pluginutils.SessionIDKey: core.ScalarFromString("test-session-id"),
		},
	)

	testCases := []defaultVpcFetchTestCase{
		fetchSortsOutOfOrderSubnetsTestCase(),
		fetchSendsDefaultFiltersTestCase(),
		fetchReadsEveryPageTestCase(),
		fetchSortsAcrossPagesTestCase(),
		fetchUsesRegionFilterTestCase(),
		fetchFallsBackToProviderRegionTestCase(),
		fetchNoDefaultVpcTestCase(),
		fetchNoDefaultSubnetsTestCase(),
		fetchDescribeVpcsErrorTestCase(),
		fetchDescribeSubnetsErrorTestCase(),
	}

	for _, tc := range testCases {
		s.Run(tc.Name, func() {
			s.runFetchTestCase(tc, providerCtx)
		})
	}
}

func (s *DefaultVpcDataSourceSuite) runFetchTestCase(
	tc defaultVpcFetchTestCase,
	providerCtx provider.Context,
) {
	resolvedRegion := ""
	factory := func(awsConfig *aws.Config, _ provider.Context) ec2service.Service {
		resolvedRegion = awsConfig.Region
		return tc.Service
	}
	configStore := utils.NewAWSConfigStore(
		[]string{},
		utils.AWSConfigFromProviderContext,
		&testutils.MockAWSConfigLoader{},
		utils.AWSConfigCacheKey,
	)

	dataSource := DefaultVpcDataSource(factory, configStore)
	output, err := dataSource.Fetch(context.Background(), &provider.DataSourceFetchInput{
		ProviderContext: providerCtx,
		DataSourceWithResolvedSubs: &provider.ResolvedDataSource{
			Filter: tc.Filter,
		},
	})

	if tc.ExpectedErrorMessage != "" {
		s.EqualError(err, tc.ExpectedErrorMessage)
		s.Nil(output)
	} else {
		s.Require().NoError(err)
		s.Require().NotNil(output)
		s.Equal(tc.ExpectedData, output.Data)
	}
	if tc.ExpectedRegion != "" {
		s.Equal(tc.ExpectedRegion, resolvedRegion)
	}
	if tc.AssertCalls != nil {
		tc.AssertCalls(&s.Suite, tc.Service)
	}
}

func fetchSortsOutOfOrderSubnetsTestCase() defaultVpcFetchTestCase {
	return defaultVpcFetchTestCase{
		Name: "fetches the default VPC with its subnets sorted by availability zone",
		Service: ec2mock.CreateEc2ServiceMock(
			withDefaultVpc(),
			ec2mock.WithDescribeSubnetsOutput(&ec2.DescribeSubnetsOutput{
				Subnets: []ec2types.Subnet{
					testSubnet("subnet-c", "us-west-2c"),
					testSubnet("subnet-a", "us-west-2a"),
					testSubnet("subnet-b", "us-west-2b"),
				},
			}),
		),
		Filter: pluginutils.CreateStringEqualsFilter("region", testProviderRegion),
		ExpectedData: expectedDefaultVpcData(
			[]string{"subnet-a", "subnet-b", "subnet-c"},
			[]string{"us-west-2a", "us-west-2b", "us-west-2c"},
		),
	}
}

func fetchSendsDefaultFiltersTestCase() defaultVpcFetchTestCase {
	return defaultVpcFetchTestCase{
		Name: "filters on the default VPC and its default subnets",
		Service: ec2mock.CreateEc2ServiceMock(
			withDefaultVpc(),
			ec2mock.WithDescribeSubnetsOutput(&ec2.DescribeSubnetsOutput{
				Subnets: []ec2types.Subnet{testSubnet("subnet-a", "us-west-2a")},
			}),
		),
		Filter: pluginutils.CreateStringEqualsFilter("region", testProviderRegion),
		ExpectedData: expectedDefaultVpcData(
			[]string{"subnet-a"},
			[]string{"us-west-2a"},
		),
		AssertCalls: func(s *suite.Suite, service *ec2mock.Ec2ServiceMock) {
			service.AssertCalledWith(
				s,
				"DescribeVpcs",
				0,
				plugintestutils.Any,
				func(arg any) bool {
					input, ok := arg.(*ec2.DescribeVpcsInput)
					return ok && s.Equal(
						map[string][]string{"is-default": {"true"}},
						filtersByName(input.Filters),
					)
				},
			)
			service.AssertCalledWith(
				s,
				"DescribeSubnets",
				0,
				plugintestutils.Any,
				func(arg any) bool {
					input, ok := arg.(*ec2.DescribeSubnetsInput)
					return ok && s.Equal(
						map[string][]string{
							"vpc-id":         {testDefaultVpcID},
							"default-for-az": {"true"},
						},
						filtersByName(input.Filters),
					)
				},
			)
		},
	}
}

func fetchReadsEveryPageTestCase() defaultVpcFetchTestCase {
	return defaultVpcFetchTestCase{
		Name: "reads every page of default subnets",
		Service: ec2mock.CreateEc2ServiceMock(
			withDefaultVpc(),
			ec2mock.WithDescribeSubnetsOutputs([]*ec2.DescribeSubnetsOutput{
				{
					Subnets:   []ec2types.Subnet{testSubnet("subnet-a", "us-west-2a")},
					NextToken: aws.String("page-2"),
				},
				{
					Subnets: []ec2types.Subnet{testSubnet("subnet-b", "us-west-2b")},
				},
			}),
		),
		Filter: pluginutils.CreateStringEqualsFilter("region", testProviderRegion),
		ExpectedData: expectedDefaultVpcData(
			[]string{"subnet-a", "subnet-b"},
			[]string{"us-west-2a", "us-west-2b"},
		),
		AssertCalls: func(s *suite.Suite, service *ec2mock.Ec2ServiceMock) {
			service.AssertCalledWith(
				s,
				"DescribeSubnets",
				1,
				plugintestutils.Any,
				func(arg any) bool {
					input, ok := arg.(*ec2.DescribeSubnetsInput)
					return ok && aws.ToString(input.NextToken) == "page-2"
				},
			)
		},
	}
}

func fetchSortsAcrossPagesTestCase() defaultVpcFetchTestCase {
	return defaultVpcFetchTestCase{
		Name: "sorts subnets from every page together, keeping each subnet with its zone",
		Service: ec2mock.CreateEc2ServiceMock(
			withDefaultVpc(),
			ec2mock.WithDescribeSubnetsOutputs([]*ec2.DescribeSubnetsOutput{
				{
					Subnets: []ec2types.Subnet{
						testSubnet("subnet-0ccc", "us-west-2d"),
						testSubnet("subnet-0aaa", "us-west-2b"),
					},
					NextToken: aws.String("page-2"),
				},
				{
					Subnets: []ec2types.Subnet{
						testSubnet("subnet-0ddd", "us-west-2a"),
						testSubnet("subnet-0bbb", "us-west-2c"),
					},
				},
			}),
		),
		Filter: pluginutils.CreateStringEqualsFilter("region", testProviderRegion),
		ExpectedData: expectedDefaultVpcData(
			[]string{"subnet-0ddd", "subnet-0aaa", "subnet-0bbb", "subnet-0ccc"},
			[]string{"us-west-2a", "us-west-2b", "us-west-2c", "us-west-2d"},
		),
	}
}

func fetchUsesRegionFilterTestCase() defaultVpcFetchTestCase {
	return defaultVpcFetchTestCase{
		Name: "looks up the default VPC in the region the filter names",
		Service: ec2mock.CreateEc2ServiceMock(
			withDefaultVpc(),
			ec2mock.WithDescribeSubnetsOutput(&ec2.DescribeSubnetsOutput{
				Subnets: []ec2types.Subnet{testSubnet("subnet-a", "eu-west-1a")},
			}),
		),
		Filter:         pluginutils.CreateStringEqualsFilter("region", testFilterRegion),
		ExpectedRegion: testFilterRegion,
		ExpectedData: expectedDefaultVpcData(
			[]string{"subnet-a"},
			[]string{"eu-west-1a"},
		),
	}
}

// Blueprints always set the region filter, so this covers the config store's fallback
// rather than a path a blueprint can reach.
func fetchFallsBackToProviderRegionTestCase() defaultVpcFetchTestCase {
	return defaultVpcFetchTestCase{
		Name: "looks up the default VPC in the provider's region when no region filter is set",
		Service: ec2mock.CreateEc2ServiceMock(
			withDefaultVpc(),
			ec2mock.WithDescribeSubnetsOutput(&ec2.DescribeSubnetsOutput{
				Subnets: []ec2types.Subnet{testSubnet("subnet-a", "us-west-2a")},
			}),
		),
		Filter:         &provider.ResolvedDataSourceFilters{},
		ExpectedRegion: testProviderRegion,
		ExpectedData: expectedDefaultVpcData(
			[]string{"subnet-a"},
			[]string{"us-west-2a"},
		),
	}
}

func fetchNoDefaultVpcTestCase() defaultVpcFetchTestCase {
	return defaultVpcFetchTestCase{
		Name: "returns an error naming the region when the region has no default VPC",
		Service: ec2mock.CreateEc2ServiceMock(
			ec2mock.WithDescribeVpcsOutputs([]*ec2.DescribeVpcsOutput{{}}),
		),
		Filter:               pluginutils.CreateStringEqualsFilter("region", testFilterRegion),
		ExpectedErrorMessage: `region "eu-west-1" has no default VPC`,
		AssertCalls: func(s *suite.Suite, service *ec2mock.Ec2ServiceMock) {
			service.AssertNotCalled(s, "DescribeSubnets")
		},
	}
}

func fetchNoDefaultSubnetsTestCase() defaultVpcFetchTestCase {
	return defaultVpcFetchTestCase{
		Name: "returns an error naming the region when the default VPC has no default subnets",
		Service: ec2mock.CreateEc2ServiceMock(
			withDefaultVpc(),
			ec2mock.WithDescribeSubnetsOutput(&ec2.DescribeSubnetsOutput{}),
		),
		Filter:               pluginutils.CreateStringEqualsFilter("region", testFilterRegion),
		ExpectedErrorMessage: `default VPC "vpc-0default" in region "eu-west-1" has no default subnets`,
	}
}

func fetchDescribeVpcsErrorTestCase() defaultVpcFetchTestCase {
	return defaultVpcFetchTestCase{
		Name: "returns an error when DescribeVpcs fails",
		Service: ec2mock.CreateEc2ServiceMock(
			ec2mock.WithDescribeVpcsError(errTestDescribeVpcs),
		),
		Filter: pluginutils.CreateStringEqualsFilter("region", testProviderRegion),
		ExpectedErrorMessage: `failed to look up the default VPC in region "us-west-2": ` +
			errTestDescribeVpcs.Error(),
	}
}

func fetchDescribeSubnetsErrorTestCase() defaultVpcFetchTestCase {
	return defaultVpcFetchTestCase{
		Name: "returns an error when DescribeSubnets fails",
		Service: ec2mock.CreateEc2ServiceMock(
			withDefaultVpc(),
			ec2mock.WithDescribeSubnetsError(errTestDescribeSubnets),
		),
		Filter: pluginutils.CreateStringEqualsFilter("region", testProviderRegion),
		ExpectedErrorMessage: `failed to look up the default subnets of default VPC "vpc-0default" ` +
			`in region "us-west-2": ` + errTestDescribeSubnets.Error(),
	}
}

func withDefaultVpc() func(*ec2mock.Ec2ServiceMock) {
	return ec2mock.WithDescribeVpcsOutputs([]*ec2.DescribeVpcsOutput{
		{
			Vpcs: []ec2types.Vpc{
				{
					VpcId:     aws.String(testDefaultVpcID),
					CidrBlock: aws.String(testDefaultVpcCIDR),
					IsDefault: aws.Bool(true),
				},
			},
		},
	})
}

func testSubnet(subnetID string, availabilityZone string) ec2types.Subnet {
	return ec2types.Subnet{
		SubnetId:         aws.String(subnetID),
		AvailabilityZone: aws.String(availabilityZone),
		VpcId:            aws.String(testDefaultVpcID),
		DefaultForAz:     aws.Bool(true),
	}
}

func expectedDefaultVpcData(
	subnetIDs []string,
	availabilityZones []string,
) map[string]*core.MappingNode {
	return map[string]*core.MappingNode{
		"vpcId":             core.MappingNodeFromString(testDefaultVpcID),
		"cidrBlock":         core.MappingNodeFromString(testDefaultVpcCIDR),
		"subnetIds":         core.MappingNodeFromStringSlice(subnetIDs),
		"availabilityZones": core.MappingNodeFromStringSlice(availabilityZones),
	}
}

func filtersByName(filters []ec2types.Filter) map[string][]string {
	byName := map[string][]string{}
	for _, filter := range filters {
		byName[aws.ToString(filter.Name)] = filter.Values
	}
	return byName
}

func TestDefaultVpcDataSourceSuite(t *testing.T) {
	suite.Run(t, new(DefaultVpcDataSourceSuite))
}
