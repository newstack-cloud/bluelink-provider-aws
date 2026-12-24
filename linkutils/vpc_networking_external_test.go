//go:build unit

package linkutils

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	ec2types "github.com/aws/aws-sdk-go-v2/service/ec2/types"
	"github.com/newstack-cloud/bluelink-provider-aws/flex"
	ec2mock "github.com/newstack-cloud/bluelink-provider-aws/internal/testutils/ec2_mock"
	resourceservicemock "github.com/newstack-cloud/bluelink-provider-aws/internal/testutils/resourceservice_mock"
	"github.com/newstack-cloud/bluelink/libs/blueprint/core"
	"github.com/newstack-cloud/bluelink/libs/blueprint/provider"
	"github.com/newstack-cloud/bluelink/libs/plugin-framework/sdk/plugintestutils"
)

// A VPC built by whoever owns it, carrying none of Bluelink's tags. Nothing writes a
// tag to it, so nothing may depend on finding one there.
func externalVPCDescribeOutput() []*ec2.DescribeVpcsOutput {
	return []*ec2.DescribeVpcsOutput{
		{
			Vpcs: []ec2types.Vpc{
				{
					VpcId: aws.String("vpc-1"),
					Tags: []ec2types.Tag{
						{Key: aws.String("Name"), Value: aws.String("platform-shared")},
					},
				},
			},
		},
	}
}

// A VPC the platform team built with Bluelink and offers as a shared network. It
// carries their flex VPC's name, which is not the name of the resource that placed
// this caller.
func bluelinkBuiltPlatformVPCDescribeOutput() []*ec2.DescribeVpcsOutput {
	return []*ec2.DescribeVpcsOutput{
		{
			Vpcs: []ec2types.Vpc{
				{
					VpcId: aws.String("vpc-1"),
					Tags: []ec2types.Tag{
						{
							Key:   aws.String(flex.TagFlexVPCName),
							Value: aws.String("platform-net"),
						},
					},
				},
			},
		},
	}
}

func callerGroupDescribeOutput(
	ownershipTagKey string,
	flexVPCName string,
) *ec2.DescribeSecurityGroupsOutput {
	return &ec2.DescribeSecurityGroupsOutput{
		SecurityGroups: []ec2types.SecurityGroup{
			{
				GroupId: aws.String("sg-caller"),
				Tags: []ec2types.Tag{
					{Key: aws.String(flex.TagFlexVPCName), Value: aws.String(flexVPCName)},
					{Key: aws.String(ownershipTagKey), Value: aws.String("caller")},
				},
			},
		},
	}
}

// Runs a security-group-pair activation, which is the simplest shape that exercises
// the flex VPC lookup without also provisioning an endpoint.
//
// Returns the mock for request assertions and the external ID the lookup resolved to,
// which is the flex VPC name the recovery arrived at.
func (s *ReconcileLinkNetworkingSuite) reconcileSGPair(
	vpcs []*ec2.DescribeVpcsOutput,
	groups *ec2.DescribeSecurityGroupsOutput,
) (*ec2mock.Ec2ServiceMock, string, error) {
	ec2Svc := ec2mock.CreateEc2ServiceMock(
		ec2mock.WithDescribeVpcsOutputs(vpcs),
		ec2mock.WithDescribeSecurityGroupsOutput(groups),
		ec2mock.WithAuthorizeSecurityGroupIngressOutput(&ec2.AuthorizeSecurityGroupIngressOutput{}),
		ec2mock.WithAuthorizeSecurityGroupEgressOutput(&ec2.AuthorizeSecurityGroupEgressOutput{}),
	)

	rs := resourceservicemock.Create(
		resourceservicemock.WithLookupResourceInState(flexVPCStateForNetworking()),
	)

	output := &provider.LinkUpdateIntermediaryResourcesOutput{LinkData: core.MappingNodeFields()}
	_, err := ReconcileLinkNetworking(
		context.Background(),
		ec2Svc,
		networkingInput(provider.LinkUpdateTypeCreate, rs),
		sgPairActivation(),
		output,
	)

	return ec2Svc, rs.LastLookupExternalID(), err
}

// An external VPC holds no flex VPC name tag, so the name is recovered from the
// caller's own security group. Without this the whole reach half is unavailable in
// external mode: every activation fails before it looks the VPC resource up.
func (s *ReconcileLinkNetworkingSuite) Test_the_flex_vpc_name_is_recovered_from_the_callers_group() {
	_, resolvedName, err := s.reconcileSGPair(
		externalVPCDescribeOutput(),
		callerGroupDescribeOutput(flex.TagFlexVPCWorkloadSecurityGroup, "orders-vpc"),
	)
	s.Require().NoError(err)

	s.Equal("orders-vpc", resolvedName)
}

// A caller that is not a placed function carries a named group rather than a workload
// group. An RDS proxy reaching its instance is the case this exists for, and accepting
// only the workload tag left every such link unable to identify its VPC at all.
func (s *ReconcileLinkNetworkingSuite) Test_a_named_group_also_identifies_the_flex_vpc() {
	_, resolvedName, err := s.reconcileSGPair(
		externalVPCDescribeOutput(),
		callerGroupDescribeOutput(flex.TagFlexVPCSecurityGroupName, "orders-vpc"),
	)
	s.Require().NoError(err)

	s.Equal("orders-vpc", resolvedName)
}

// The caller's own groups answer before the VPC's tag is consulted. A platform team
// that built their shared VPC with Bluelink leaves their own flex VPC name on it, and
// that is not the name of the resource that placed this caller: resolving to it would
// fail the lookup, or worse, find a different flex VPC resource in this blueprint.
func (s *ReconcileLinkNetworkingSuite) Test_the_callers_group_wins_over_the_vpcs_own_tag() {
	ec2Svc, resolvedName, err := s.reconcileSGPair(
		bluelinkBuiltPlatformVPCDescribeOutput(),
		callerGroupDescribeOutput(flex.TagFlexVPCWorkloadSecurityGroup, "orders-vpc"),
	)
	s.Require().NoError(err)

	s.Equal("orders-vpc", resolvedName)
	ec2Svc.AssertNotCalled(&s.Suite, "DescribeVpcs")
}

// Narrowed to the caller's own groups and to groups carrying a flex VPC name, so a
// group belonging to something else cannot answer.
func (s *ReconcileLinkNetworkingSuite) Test_the_group_lookup_is_narrowed_to_the_callers_groups() {
	ec2Svc, _, err := s.reconcileSGPair(
		externalVPCDescribeOutput(),
		callerGroupDescribeOutput(flex.TagFlexVPCWorkloadSecurityGroup, "orders-vpc"),
	)
	s.Require().NoError(err)

	ec2Svc.AssertCalledWith(
		&s.Suite,
		"DescribeSecurityGroups",
		0,
		plugintestutils.Any,
		&ec2.DescribeSecurityGroupsInput{
			Filters: []ec2types.Filter{
				{Name: aws.String("group-id"), Values: []string{"sg-caller"}},
				// Tested for presence rather than for a value: the tag holds the flex
				// VPC's name, which is what is being recovered.
				{Name: aws.String("tag-key"), Values: []string{flex.TagFlexVPCName}},
			},
		},
	)
}

// A group the author attached themselves carries no tag saying Bluelink minted it for
// a placement, so it cannot answer for which flex VPC the caller belongs to even if it
// happens to carry a flex VPC name.
func (s *ReconcileLinkNetworkingSuite) Test_a_group_bluelink_did_not_mint_cannot_answer() {
	_, _, err := s.reconcileSGPair(
		externalVPCDescribeOutput(),
		&ec2.DescribeSecurityGroupsOutput{
			SecurityGroups: []ec2types.SecurityGroup{
				{
					GroupId: aws.String("sg-authors-own"),
					Tags: []ec2types.Tag{
						{
							Key:   aws.String(flex.TagFlexVPCName),
							Value: aws.String("not-really-a-flex-vpc"),
						},
					},
				},
			},
		},
	)

	s.Require().Error(err)
	s.Contains(err.Error(), "vpc-1")
	s.Contains(err.Error(), flex.TagFlexVPCName)
}

// Groups from two flex VPCs give two different answers, and picking either would make
// the activation depend on the order EC2 returned them in.
func (s *ReconcileLinkNetworkingSuite) Test_groups_from_two_flex_vpcs_are_reported() {
	_, _, err := s.reconcileSGPair(
		externalVPCDescribeOutput(),
		&ec2.DescribeSecurityGroupsOutput{
			SecurityGroups: []ec2types.SecurityGroup{
				{
					GroupId: aws.String("sg-caller"),
					Tags: []ec2types.Tag{
						{
							Key:   aws.String(flex.TagFlexVPCName),
							Value: aws.String("orders-vpc"),
						},
						{
							Key:   aws.String(flex.TagFlexVPCWorkloadSecurityGroup),
							Value: aws.String("caller"),
						},
					},
				},
				{
					GroupId: aws.String("sg-stale"),
					Tags: []ec2types.Tag{
						{
							Key:   aws.String(flex.TagFlexVPCName),
							Value: aws.String("archive-vpc"),
						},
						{
							Key:   aws.String(flex.TagFlexVPCWorkloadSecurityGroup),
							Value: aws.String("caller"),
						},
					},
				},
			},
		},
	)

	s.Require().Error(err)
	s.Contains(err.Error(), "archive-vpc")
	s.Contains(err.Error(), "orders-vpc")
}

// A caller in a VPC Bluelink created still resolves, from the workload group the
// placement link minted there, so the owned modes are unaffected.
func (s *ReconcileLinkNetworkingSuite) Test_an_owned_vpc_resolves_from_its_placement_group() {
	_, resolvedName, err := s.reconcileSGPair(
		flexVPCDescribeOutput(),
		callerGroupDescribeOutput(flex.TagFlexVPCWorkloadSecurityGroup, "orders-vpc"),
	)
	s.Require().NoError(err)

	s.Equal("orders-vpc", resolvedName)
}
