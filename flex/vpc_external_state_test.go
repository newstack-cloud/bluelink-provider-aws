//go:build unit

package flex

import (
	"context"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	"github.com/aws/aws-sdk-go-v2/service/ec2/types"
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

type FlexVPCExternalStateSuite struct {
	suite.Suite
}

func TestFlexVPCExternalStateSuite(t *testing.T) {
	suite.Run(t, new(FlexVPCExternalStateSuite))
}

const (
	externalVPCID       = "vpc-owned-by-the-platform-team"
	externalInstanceID  = "test-instance-id"
	externalFlexVPCName = "app-network"
)

// A VPC built by whoever owns it, carrying none of Bluelink's tags. That is the point
// of the fixture: nothing below may depend on a tag only Bluelink writes.
func externalVPC() types.Vpc {
	return types.Vpc{
		VpcId:     aws.String(externalVPCID),
		CidrBlock: aws.String("172.16.0.0/16"),
		Tags: []types.Tag{
			{Key: aws.String("Name"), Value: aws.String("platform-shared")},
			{Key: aws.String("cost-centre"), Value: aws.String("platform")},
		},
	}
}

func externalModeSpec(declaration *core.MappingNode) *core.MappingNode {
	return core.MappingNodeFields(
		"name", core.MappingNodeFromString(externalFlexVPCName),
		"mode", core.MappingNodeFromString(ModeExternal),
		"externalNetwork", declaration,
	)
}

func externalTierDeclaration(egress string, subnetIDs ...string) *core.MappingNode {
	ids := make([]*core.MappingNode, 0, len(subnetIDs))
	for _, subnetID := range subnetIDs {
		ids = append(ids, core.MappingNodeFromString(subnetID))
	}

	return core.MappingNodeFields(
		"ids", core.MappingNodeItems(ids...),
		"egress", core.MappingNodeFromString(egress),
	)
}

func externalSubnet(subnetID string, availabilityZone string, cidrBlock string) types.Subnet {
	return types.Subnet{
		SubnetId:         aws.String(subnetID),
		AvailabilityZone: aws.String(availabilityZone),
		CidrBlock:        aws.String(cidrBlock),
		VpcId:            aws.String(externalVPCID),
	}
}

func externalVPCConfigStore(
	loader *testutils.MockAWSConfigLoader,
) *utils.AWSConfigStore {
	return utils.NewAWSConfigStore(
		[]string{},
		utils.AWSConfigFromProviderContext,
		loader,
		utils.AWSConfigCacheKey,
	)
}

func externalProviderContext() provider.Context {
	return plugintestutils.NewTestProviderContext(
		"aws",
		map[string]*core.ScalarValue{
			"region": core.ScalarFromString("eu-west-2"),
		},
		map[string]*core.ScalarValue{
			"sessionID": core.ScalarFromString("test-session-id"),
		},
	)
}

func (s *FlexVPCExternalStateSuite) externalState(
	mock *ec2mock.Ec2ServiceMock,
	spec *core.MappingNode,
) (*provider.ResourceGetExternalStateOutput, error) {
	resource := VPCResource(
		func(awsConfig *aws.Config, providerContext provider.Context) ec2service.Service {
			return mock
		},
		nil,
		externalVPCConfigStore(&testutils.MockAWSConfigLoader{}),
	)

	return resource.GetExternalState(context.Background(), &provider.ResourceGetExternalStateInput{
		InstanceID:          externalInstanceID,
		ResourceID:          externalFlexVPCName,
		CurrentResourceSpec: spec,
		ProviderContext:     externalProviderContext(),
	})
}

// The whole of external state in one expected value, so a field that is dropped,
// renamed or newly reported fails here rather than passing a set of field-by-field
// assertions that never mentioned it.
//
// The declaration says which tier each subnet is in; EC2 says where it is, what its
// range is and whether it is dual-stack. Neither fact is available from the other
// source. Everything the blueprint authored is carried through from the spec unchanged,
// because state is built from the resolved spec plus the computed fields, so a value
// reported differently here reads as a change on every plan.
func (s *FlexVPCExternalStateSuite) Test_external_state() {
	loader := &testutils.MockAWSConfigLoader{}

	declaration := core.MappingNodeFields(
		"vpcId", core.MappingNodeFromString(externalVPCID),
		"subnets", core.MappingNodeFields(
			"private", externalTierDeclaration(
				EgressInternet, "subnet-private-a", "subnet-private-b",
			),
			"public", externalTierDeclaration(EgressNone, "subnet-public-a"),
		),
	)

	testCases := []plugintestutils.ResourceGetExternalStateTestCase[*aws.Config, ec2service.Service]{
		{
			Name: "reports the declared topology with the facts read from EC2",
			ServiceFactory: ec2mock.CreateEc2ServiceMockFactory(
				ec2mock.WithDescribeVpcsOutputs([]*ec2.DescribeVpcsOutput{
					{Vpcs: []types.Vpc{externalVPC()}},
				}),
				ec2mock.WithDescribeSubnetsOutput(&ec2.DescribeSubnetsOutput{
					Subnets: []types.Subnet{
						// Returned out of availability zone order, and in an order where
						// sorting by ID would give a different answer from sorting by
						// zone, so the tier lists pin the sort key and not just the set.
						externalSubnet("subnet-private-b", "eu-west-2a", "172.16.1.0/24"),
						externalSubnet("subnet-public-a", "eu-west-2b", "172.16.2.0/24"),
						{
							SubnetId:         aws.String("subnet-private-a"),
							AvailabilityZone: aws.String("eu-west-2c"),
							CidrBlock:        aws.String("172.16.3.0/24"),
							VpcId:            aws.String(externalVPCID),
							Ipv6CidrBlockAssociationSet: []types.SubnetIpv6CidrBlockAssociation{
								{Ipv6CidrBlock: aws.String("2001:db8:1::/64")},
							},
						},
						// The owner's other subnets, which the declaration does not
						// mention. They are not this resource's to speak for.
						externalSubnet("subnet-owned-by-someone-else", "eu-west-2a", "172.16.9.0/24"),
						// Declared, but in a different VPC. Adopting it would hand
						// placement a subnet outside the VPC the blueprint named.
						{
							SubnetId:         aws.String("subnet-private-b"),
							AvailabilityZone: aws.String("eu-west-2a"),
							VpcId:            aws.String("vpc-somewhere-else"),
						},
					},
				}),
				ec2mock.WithDescribeSecurityGroupsOutput(&ec2.DescribeSecurityGroupsOutput{
					SecurityGroups: []types.SecurityGroup{
						{
							GroupId: aws.String("sg-orders-db"),
							Tags: []types.Tag{
								{
									Key:   aws.String(TagFlexVPCName),
									Value: aws.String(externalFlexVPCName),
								},
								{
									Key:   aws.String(TagFlexVPCSecurityGroupName),
									Value: aws.String("orders-db"),
								},
								{
									Key:   aws.String(TagFlexVPCSecurityGroupNameOwner),
									Value: aws.String(externalInstanceID),
								},
							},
						},
					},
				}),
			),
			ConfigStore: externalVPCConfigStore(loader),
			Input: &provider.ResourceGetExternalStateInput{
				InstanceID:          externalInstanceID,
				ResourceID:          externalFlexVPCName,
				CurrentResourceSpec: externalModeSpec(declaration),
				ProviderContext:     externalProviderContext(),
			},
			ExpectedOutput: &provider.ResourceGetExternalStateOutput{
				ResourceSpecState: core.MappingNodeFields(
					"name", core.MappingNodeFromString(externalFlexVPCName),
					"mode", core.MappingNodeFromString(ModeExternal),
					"externalNetwork", declaration,
					"vpcId", core.MappingNodeFromString(externalVPCID),
					"subnets", core.MappingNodeFields(
						"subnet-private-a", core.MappingNodeFields(
							"id", core.MappingNodeFromString("subnet-private-a"),
							"availabilityZone", core.MappingNodeFromString("eu-west-2c"),
							"subnetType", core.MappingNodeFromString(SubnetTierPrivate),
							"ipv6CidrBlock", core.MappingNodeFromString("2001:db8:1::/64"),
							"cidrBlock", core.MappingNodeFromString("172.16.3.0/24"),
							"egress", core.MappingNodeFromString(EgressInternet),
						),
						"subnet-private-b", core.MappingNodeFields(
							"id", core.MappingNodeFromString("subnet-private-b"),
							"availabilityZone", core.MappingNodeFromString("eu-west-2a"),
							"subnetType", core.MappingNodeFromString(SubnetTierPrivate),
							"cidrBlock", core.MappingNodeFromString("172.16.1.0/24"),
							"egress", core.MappingNodeFromString(EgressInternet),
						),
						"subnet-public-a", core.MappingNodeFields(
							"id", core.MappingNodeFromString("subnet-public-a"),
							"availabilityZone", core.MappingNodeFromString("eu-west-2b"),
							"subnetType", core.MappingNodeFromString(SubnetTierPublic),
							"cidrBlock", core.MappingNodeFromString("172.16.2.0/24"),
							"egress", core.MappingNodeFromString(EgressNone),
						),
					),
					"privateSubnetIds", core.MappingNodeItems(
						core.MappingNodeFromString("subnet-private-b"),
						core.MappingNodeFromString("subnet-private-a"),
					),
					"publicSubnetIds", core.MappingNodeItems(
						core.MappingNodeFromString("subnet-public-a"),
					),
					"routeTables", &core.MappingNode{},
					"securityGroupIds", &core.MappingNode{},
					"securityGroupIdsByName", core.MappingNodeFields(
						"orders-db", core.MappingNodeFromString("sg-orders-db"),
					),
					"networkAcls", &core.MappingNode{},
					"gateways", core.MappingNodeFields(
						"natGateways", core.MappingNodeItems(),
					),
				),
			},
		},
		{
			Name: "reports a declared subnet that no longer exists as gone",
			// Somebody else owns this VPC and may remove a subnet from under the
			// blueprint. That has to show up as a change the author can see, not as a
			// deploy that refuses to run and blocks every unrelated change with it.
			ServiceFactory: ec2mock.CreateEc2ServiceMockFactory(
				ec2mock.WithDescribeVpcsOutputs([]*ec2.DescribeVpcsOutput{
					{Vpcs: []types.Vpc{externalVPC()}},
				}),
				ec2mock.WithDescribeSubnetsOutput(&ec2.DescribeSubnetsOutput{
					Subnets: []types.Subnet{
						externalSubnet("subnet-private-a", "eu-west-2a", "172.16.1.0/24"),
					},
				}),
				ec2mock.WithDescribeSecurityGroupsOutput(&ec2.DescribeSecurityGroupsOutput{}),
			),
			ConfigStore: externalVPCConfigStore(loader),
			Input: &provider.ResourceGetExternalStateInput{
				InstanceID: externalInstanceID,
				ResourceID: externalFlexVPCName,
				CurrentResourceSpec: externalModeSpec(core.MappingNodeFields(
					"vpcId", core.MappingNodeFromString(externalVPCID),
					"subnets", core.MappingNodeFields(
						"private", externalTierDeclaration(
							EgressInternet, "subnet-private-a", "subnet-private-gone",
						),
					),
				)),
				ProviderContext: externalProviderContext(),
			},
			ExpectedOutput: &provider.ResourceGetExternalStateOutput{
				ResourceSpecState: core.MappingNodeFields(
					"name", core.MappingNodeFromString(externalFlexVPCName),
					"mode", core.MappingNodeFromString(ModeExternal),
					"externalNetwork", core.MappingNodeFields(
						"vpcId", core.MappingNodeFromString(externalVPCID),
						"subnets", core.MappingNodeFields(
							"private", externalTierDeclaration(
								EgressInternet, "subnet-private-a", "subnet-private-gone",
							),
						),
					),
					"vpcId", core.MappingNodeFromString(externalVPCID),
					"subnets", core.MappingNodeFields(
						"subnet-private-a", core.MappingNodeFields(
							"id", core.MappingNodeFromString("subnet-private-a"),
							"availabilityZone", core.MappingNodeFromString("eu-west-2a"),
							"subnetType", core.MappingNodeFromString(SubnetTierPrivate),
							"cidrBlock", core.MappingNodeFromString("172.16.1.0/24"),
							"egress", core.MappingNodeFromString(EgressInternet),
						),
					),
					"privateSubnetIds", core.MappingNodeItems(
						core.MappingNodeFromString("subnet-private-a"),
					),
					"publicSubnetIds", core.MappingNodeItems(),
					"routeTables", &core.MappingNode{},
					"securityGroupIds", &core.MappingNode{},
					"securityGroupIdsByName", core.MappingNodeFields(),
					"networkAcls", &core.MappingNode{},
					"gateways", core.MappingNodeFields(
						"natGateways", core.MappingNodeItems(),
					),
				),
			},
		},
	}

	plugintestutils.RunResourceGetExternalStateTestCases(
		testCases,
		func(
			serviceFactory pluginutils.ServiceFactory[*aws.Config, ec2service.Service],
			configStore pluginutils.ServiceConfigStore[*aws.Config],
		) provider.Resource {
			return VPCResource(serviceFactory, nil, configStore)
		},
		&s.Suite,
	)
}

// Every filter here is load-bearing. The subnet IDs bound the result to the
// declaration, the VPC ID stops a subnet in someone else's VPC being adopted into a
// tier of this one, and the named-group lookup is scoped so that a shared external VPC
// cannot hand this blueprint a group belonging to another VPC or another application.
func (s *FlexVPCExternalStateSuite) Test_the_requests_are_scoped_to_what_this_blueprint_declared() {
	mock := ec2mock.CreateEc2ServiceMock(
		ec2mock.WithDescribeVpcsOutputs([]*ec2.DescribeVpcsOutput{
			{Vpcs: []types.Vpc{externalVPC()}},
		}),
		ec2mock.WithDescribeSubnetsOutput(&ec2.DescribeSubnetsOutput{
			Subnets: []types.Subnet{
				externalSubnet("subnet-private-a", "eu-west-2a", "172.16.1.0/24"),
			},
		}),
		ec2mock.WithDescribeSecurityGroupsOutput(&ec2.DescribeSecurityGroupsOutput{}),
	)

	_, err := s.externalState(mock, externalModeSpec(core.MappingNodeFields(
		"vpcId", core.MappingNodeFromString(externalVPCID),
		"subnets", core.MappingNodeFields(
			"private", externalTierDeclaration(
				EgressInternet, "subnet-private-b", "subnet-private-a",
			),
		),
	)))
	s.Require().NoError(err)

	// Looked up by ID through a filter rather than through VpcIds, so a VPC that has
	// been removed comes back empty instead of as an InvalidVpcID.NotFound.
	mock.AssertCalledWith(
		&s.Suite,
		"DescribeVpcs",
		0,
		plugintestutils.Any,
		&ec2.DescribeVpcsInput{
			Filters: []types.Filter{
				{Name: aws.String("vpc-id"), Values: []string{externalVPCID}},
			},
		},
	)

	mock.AssertCalledWith(
		&s.Suite,
		"DescribeSubnets",
		0,
		plugintestutils.Any,
		&ec2.DescribeSubnetsInput{
			Filters: []types.Filter{
				{Name: aws.String("vpc-id"), Values: []string{externalVPCID}},
				{
					Name: aws.String("subnet-id"),
					// Sorted, so the request is the same on every run whatever order
					// the tiers were declared in.
					Values: []string{"subnet-private-a", "subnet-private-b"},
				},
			},
		},
	)

	mock.AssertCalledWith(
		&s.Suite,
		"DescribeSecurityGroups",
		0,
		plugintestutils.Any,
		&ec2.DescribeSecurityGroupsInput{
			Filters: []types.Filter{
				{Name: aws.String("vpc-id"), Values: []string{externalVPCID}},
				{
					Name:   aws.String("tag:" + TagFlexVPCName),
					Values: []string{externalFlexVPCName},
				},
				{
					Name:   aws.String("tag:" + TagFlexVPCSecurityGroupNameOwner),
					Values: []string{externalInstanceID},
				},
			},
		},
	)
}

// Nothing about the owner's own configuration is read or reported. The author cannot
// declare any of it, so reporting it would be drift they have no way to resolve, and
// not reading it keeps ec2:DescribeVpcAttribute off what a deploy principal needs.
func (s *FlexVPCExternalStateSuite) Test_the_network_the_owner_controls_is_not_read() {
	mock := ec2mock.CreateEc2ServiceMock(
		ec2mock.WithDescribeVpcsOutputs([]*ec2.DescribeVpcsOutput{
			{Vpcs: []types.Vpc{externalVPC()}},
		}),
		ec2mock.WithDescribeSubnetsOutput(&ec2.DescribeSubnetsOutput{}),
		ec2mock.WithDescribeSecurityGroupsOutput(&ec2.DescribeSecurityGroupsOutput{}),
	)

	output, err := s.externalState(mock, externalModeSpec(core.MappingNodeFields(
		"vpcId", core.MappingNodeFromString(externalVPCID),
	)))
	s.Require().NoError(err)

	state := output.ResourceSpecState
	for _, field := range []string{"routeTables", "networkAcls", "securityGroupIds"} {
		s.Require().Contains(state.Fields, field, "%q must be reported, as empty", field)
		s.Empty(state.Fields[field].Items)
		s.Empty(state.Fields[field].Fields)
	}

	// The real CIDR of the fixture VPC is 172.16.0.0/16, and it is deliberately not
	// here: the author cannot declare a CIDR in this mode, so reporting the owner's
	// would be a change on every plan that nothing could resolve.
	s.NotContains(state.Fields, "cidrBlock")
	s.NotContains(state.Fields, "region")

	mock.AssertNotCalled(&s.Suite, "DescribeVpcAttribute")
	mock.AssertNotCalled(&s.Suite, "DescribeRouteTables")
	mock.AssertNotCalled(&s.Suite, "DescribeNetworkAcls")
	mock.AssertNotCalled(&s.Suite, "DescribeInternetGateways")
	mock.AssertNotCalled(&s.Suite, "DescribeNatGateways")
}

// A declaration with no subnets asks EC2 about nothing.
func (s *FlexVPCExternalStateSuite) Test_a_declaration_with_no_subnets_requests_none() {
	mock := ec2mock.CreateEc2ServiceMock(
		ec2mock.WithDescribeVpcsOutputs([]*ec2.DescribeVpcsOutput{
			{Vpcs: []types.Vpc{externalVPC()}},
		}),
		ec2mock.WithDescribeSecurityGroupsOutput(&ec2.DescribeSecurityGroupsOutput{}),
	)

	output, err := s.externalState(mock, externalModeSpec(core.MappingNodeFields(
		"vpcId", core.MappingNodeFromString(externalVPCID),
		"subnets", core.MappingNodeFields(
			"private", core.MappingNodeFields(
				"egress", core.MappingNodeFromString(EgressInternet),
			),
		),
	)))
	s.Require().NoError(err)

	s.Empty(output.ResourceSpecState.Fields["subnets"].Fields)
	s.Empty(output.ResourceSpecState.Fields["privateSubnetIds"].Items)
	mock.AssertNotCalled(&s.Suite, "DescribeSubnets")
}

func (s *FlexVPCExternalStateSuite) Test_a_declared_vpc_that_is_not_there_names_its_field() {
	mock := ec2mock.CreateEc2ServiceMock(
		ec2mock.WithDescribeVpcsOutputs([]*ec2.DescribeVpcsOutput{{Vpcs: []types.Vpc{}}}),
	)

	_, err := s.externalState(mock, externalModeSpec(core.MappingNodeFields(
		"vpcId", core.MappingNodeFromString(externalVPCID),
	)))
	s.Require().Error(err)
	s.Contains(err.Error(), "externalNetwork.vpcId")
	s.Contains(err.Error(), externalVPCID)
}

func (s *FlexVPCExternalStateSuite) Test_external_mode_with_no_declaration_is_reported() {
	_, err := s.externalState(ec2mock.CreateEc2ServiceMock(), core.MappingNodeFields(
		"name", core.MappingNodeFromString(externalFlexVPCName),
		"mode", core.MappingNodeFromString(ModeExternal),
	))
	s.Require().Error(err)
	s.Contains(err.Error(), "externalNetwork is required")
}

// Caught at author time by the schema as well, but the parse keeps its own check for a
// declaration whose subnet IDs were still substitutions when the schema saw them.
func (s *FlexVPCExternalStateSuite) Test_a_subnet_declared_in_two_tiers_is_reported() {
	_, err := s.externalState(
		ec2mock.CreateEc2ServiceMock(),
		externalModeSpec(core.MappingNodeFields(
			"vpcId", core.MappingNodeFromString(externalVPCID),
			"subnets", core.MappingNodeFields(
				"private", externalTierDeclaration(EgressInternet, "subnet-shared"),
				"public", externalTierDeclaration(EgressNone, "subnet-shared"),
			),
		)),
	)
	s.Require().Error(err)
	s.Contains(err.Error(), "subnet-shared")
	s.Contains(err.Error(), "more than one subnet tier")
}
