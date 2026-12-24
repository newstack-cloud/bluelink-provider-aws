package flex

import (
	"context"
	"errors"
	"fmt"
	"sort"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	"github.com/aws/aws-sdk-go-v2/service/ec2/types"
	ec2service "github.com/newstack-cloud/bluelink-provider-aws/services/ec2/service"
	"github.com/newstack-cloud/bluelink/libs/blueprint/core"
	"github.com/newstack-cloud/bluelink/libs/blueprint/provider"
	"github.com/newstack-cloud/bluelink/libs/plugin-framework/sdk/pluginutils"
)

// The topology of an external VPC as the blueprint declares it.
//
// Every other mode discovers this from tags Bluelink wrote. An external VPC carries
// none of them, and the two facts placement needs cannot be read back from EC2 with
// any confidence, so they are declared instead and this is the parsed form of that
// declaration.
type externalNetwork struct {
	vpcID string
	tiers map[string]*externalSubnetTier
}

type externalSubnetTier struct {
	subnetIDs []string
	egress    string
}

func parseExternalNetwork(resourceSpecData *core.MappingNode) (*externalNetwork, error) {
	declaration, hasDeclaration := pluginutils.GetValueByPath(
		"$.externalNetwork",
		resourceSpecData,
	)
	if !hasDeclaration || declaration == nil {
		return nil, errors.New(
			"externalNetwork is required for a flex VPC in external mode, as it is " +
				"what identifies the VPC and describes its topology",
		)
	}

	vpcIDValue, _ := pluginutils.GetValueByPath("$.vpcId", declaration)
	vpcID := core.StringValue(vpcIDValue)
	if vpcID == "" {
		return nil, errors.New(
			"externalNetwork.vpcId is required for a flex VPC in external mode, as it " +
				"is the identity of the VPC in this mode",
		)
	}

	network := &externalNetwork{
		vpcID: vpcID,
		tiers: map[string]*externalSubnetTier{},
	}

	for _, tier := range []string{SubnetTierPrivate, SubnetTierPublic} {
		declared, _ := pluginutils.GetValueByPath(
			fmt.Sprintf("$.subnets.%s", tier),
			declaration,
		)
		if declared == nil {
			continue
		}
		network.tiers[tier] = parseExternalSubnetTier(declared)
	}

	if overlapping := network.subnetsInMoreThanOneTier(); len(overlapping) > 0 {
		return nil, fmt.Errorf(
			"externalNetwork declares %s in more than one subnet tier, and a subnet "+
				"belongs to exactly one tier. Placement selects subnets by tier, so a "+
				"subnet in both would decide for itself whether a workload placed in it "+
				"is reachable from the internet",
			joinQuoted(overlapping),
		)
	}

	return network, nil
}

// Subnet IDs declared under both tiers, sorted so the message naming them reads the
// same on every run.
func (n *externalNetwork) subnetsInMoreThanOneTier() []string {
	private, hasPrivate := n.tiers[SubnetTierPrivate]
	public, hasPublic := n.tiers[SubnetTierPublic]
	if !hasPrivate || !hasPublic {
		return nil
	}

	inPublic := map[string]bool{}
	for _, subnetID := range public.subnetIDs {
		inPublic[subnetID] = true
	}

	overlapping := []string{}
	for _, subnetID := range private.subnetIDs {
		if inPublic[subnetID] {
			overlapping = append(overlapping, subnetID)
		}
	}
	sort.Strings(overlapping)

	return overlapping
}

func parseExternalSubnetTier(declared *core.MappingNode) *externalSubnetTier {
	egressValue, _ := pluginutils.GetValueByPath("$.egress", declared)
	idsValue, _ := pluginutils.GetValueByPath("$.ids", declared)

	tier := &externalSubnetTier{
		egress:    core.StringValue(egressValue),
		subnetIDs: []string{},
	}

	if idsValue == nil {
		return tier
	}

	seen := map[string]bool{}
	for _, item := range idsValue.Items {
		subnetID := core.StringValue(item)
		if subnetID == "" || seen[subnetID] {
			continue
		}
		seen[subnetID] = true
		tier.subnetIDs = append(tier.subnetIDs, subnetID)
	}

	return tier
}

// The tier a subnet was declared in, empty for a subnet the declaration does not
// mention.
func (n *externalNetwork) tierOfSubnet(subnetID string) string {
	for _, tier := range []string{SubnetTierPrivate, SubnetTierPublic} {
		declared, hasTier := n.tiers[tier]
		if !hasTier {
			continue
		}
		for _, declaredID := range declared.subnetIDs {
			if declaredID == subnetID {
				return tier
			}
		}
	}

	return ""
}

// Sorted so the describe below is the same request on every run, which is what makes
// its recorded form assertable.
func (n *externalNetwork) declaredSubnetIDs() []string {
	subnetIDs := []string{}
	for _, tier := range n.tiers {
		subnetIDs = append(subnetIDs, tier.subnetIDs...)
	}
	sort.Strings(subnetIDs)

	return subnetIDs
}

// Reads back the state of a VPC Bluelink does not own.
//
// Nothing here is discovered by tag, because none of Bluelink's tags are on the VPC or
// its subnets. The topology comes from the declaration and EC2 is asked only for the
// facts the declaration cannot carry: which availability zone each subnet is in, its
// address ranges, and whether it is dual-stack.
//
// The route tables, network ACLs and gateways of an external VPC belong to whoever
// built it. They are reported empty rather than discovered, because reporting them
// would imply this resource speaks for them, and it does not: nothing here creates,
// changes or removes any of them.
func (v *vpcResourceActions) getExternalVPCState(
	ctx context.Context,
	service ec2service.Service,
	input *provider.ResourceGetExternalStateInput,
) (*provider.ResourceGetExternalStateOutput, error) {
	network, err := parseExternalNetwork(input.CurrentResourceSpec)
	if err != nil {
		return nil, err
	}

	if err := confirmExternalVPCExists(ctx, service, network.vpcID); err != nil {
		return nil, err
	}

	subnets, err := v.getDeclaredSubnets(ctx, service, network)
	if err != nil {
		return nil, err
	}

	namedGroupIDs, err := namedSecurityGroupIDs(
		ctx,
		service,
		vpcNameFromSpec(input.CurrentResourceSpec),
		network.vpcID,
		input.InstanceID,
	)
	if err != nil {
		return nil, err
	}

	return &provider.ResourceGetExternalStateOutput{
		ResourceSpecState: buildExternalVPCSpecState(
			input.CurrentResourceSpec,
			network,
			subnets,
			namedGroupIDs,
		),
	}, nil
}

// Fields the blueprint authors rather than the environment reports.
//
// Every one of them is carried through from the spec in hand, unchanged. State for a
// resource is built from its resolved spec plus its computed fields, so an author field
// that external state reports differently from the spec reads as a change on every
// plan, and one it omits reads as a removal. Several of these are rejected by this
// schema in external mode and therefore hold only their defaults, which is exactly why
// they have to be echoed rather than sourced from the VPC: reporting the real CIDR of a
// VPC the author cannot declare a CIDR for would report drift that nothing can resolve.
var externalModeAuthorFields = []string{
	"name",
	"mode",
	"externalNetwork",
	"preset",
	"cidrBlock",
	"enableDNSSupport",
	"enableDNSHostnames",
	"region",
	"tags",
	"securityGroups",
}

func buildExternalVPCSpecState(
	resourceSpecData *core.MappingNode,
	network *externalNetwork,
	subnets *core.MappingNode,
	namedGroupIDs map[string]string,
) *core.MappingNode {
	specState := core.MappingNodeFields(
		"vpcId",
		core.MappingNodeFromString(network.vpcID),
		"subnets",
		subnets,
		"privateSubnetIds",
		specSubnetIdsByTier(subnets, SubnetTierPrivate),
		"publicSubnetIds",
		specSubnetIdsByTier(subnets, SubnetTierPublic),
		"routeTables",
		&core.MappingNode{},
		// Empty in this mode rather than discovered. This output is the VPC's own base
		// group, which the other modes create and every caller in the VPC shares.
		// Nothing creates one in a VPC Bluelink does not own, and adopting a group the
		// owner made would hand callers reach that was never granted to them.
		"securityGroupIds",
		&core.MappingNode{},
		// The groups this application does own in the external VPC: one per name it
		// declared, created empty and found again by its own tags. These are what a
		// database or cache in the VPC references, and what an access link pairs a
		// placed workload's group with.
		"securityGroupIdsByName",
		toSpecComputedSecurityGroupIdsByName(namedGroupIDs),
		"networkAcls",
		&core.MappingNode{},
		"gateways",
		core.MappingNodeFields("natGateways", core.MappingNodeItems()),
	)

	for _, field := range externalModeAuthorFields {
		value, authored := pluginutils.GetValueByPath("$."+field, resourceSpecData)
		if !authored {
			continue
		}
		specState.Fields[field] = value
	}

	return specState
}

// Confirms the declared VPC is there, without reading anything off it.
//
// Nothing about an external VPC's own configuration is reported: the author cannot
// declare any of it, so reporting it would be drift they have no way to resolve. The
// call is made for its answer alone, so that a wrong or stale identifier is named here
// rather than surfacing later as a failure to place a workload.
func confirmExternalVPCExists(
	ctx context.Context,
	service ec2service.Service,
	vpcID string,
) error {
	output, err := service.DescribeVpcs(ctx, &ec2.DescribeVpcsInput{
		// Filtered rather than passed as VpcIds so a VPC that has been removed comes
		// back as an empty result and can be reported against the field that named it,
		// instead of as an InvalidVpcID.NotFound from EC2.
		Filters: []types.Filter{
			{Name: aws.String("vpc-id"), Values: []string{vpcID}},
		},
	})
	if err != nil {
		return err
	}

	if output == nil || len(output.Vpcs) == 0 {
		return fmt.Errorf(
			"externalNetwork.vpcId names VPC %s, which does not exist in this account "+
				"and region. An external VPC is not created here, so it has to already "+
				"exist for anything to be placed in it",
			vpcID,
		)
	}

	return nil
}

// Reads the declared subnets back from EC2, keyed by subnet ID with the tier they were
// declared in.
//
// A declared subnet that no longer exists, or that belongs to some other VPC, is
// absent from the result rather than an error. That surfaces in a change set as the
// subnet leaving the VPC's state, which is a change the author can see and act on,
// where failing the deploy would block every unrelated change in the blueprint on a
// subnet somebody else removed.
func (v *vpcResourceActions) getDeclaredSubnets(
	ctx context.Context,
	service ec2service.Service,
	network *externalNetwork,
) (*core.MappingNode, error) {
	declaredIDs := network.declaredSubnetIDs()
	if len(declaredIDs) == 0 {
		return core.MappingNodeFields(), nil
	}

	output, err := service.DescribeSubnets(ctx, &ec2.DescribeSubnetsInput{
		// Both filters matter. The subnet IDs bound the result to what was declared, and
		// the VPC ID is what makes a subnet in a different VPC read as undeclared rather
		// than being adopted into this VPC's tiers.
		Filters: []types.Filter{
			{Name: aws.String("vpc-id"), Values: []string{network.vpcID}},
			{Name: aws.String("subnet-id"), Values: declaredIDs},
		},
	})
	if err != nil {
		return nil, err
	}

	subnets := core.MappingNodeFields()
	if output == nil {
		return subnets, nil
	}

	for _, subnet := range output.Subnets {
		subnetID := aws.ToString(subnet.SubnetId)
		tier := network.tierOfSubnet(subnetID)
		if tier == "" {
			continue
		}
		// Checked again on the response and not left to the request filter alone. A
		// subnet adopted from another VPC would be handed to placement as one of this
		// VPC's tiers, and the filter is one edit away from being the only thing
		// standing between a declaration and that.
		if aws.ToString(subnet.VpcId) != network.vpcID {
			continue
		}
		// Keyed by ID, where a discovered topology is keyed by the subnet name tag.
		// There is no such tag here, and the ID is the only name the author gave it.
		subnets.Fields[subnetID] = toSpecComputedExternalSubnet(
			&subnet,
			tier,
			network.tiers[tier].egress,
		)
	}

	return subnets, nil
}

// The declared egress and the subnet's address range travel with the subnet because
// both are read per subnet by whatever places a workload in it: egress decides what
// outbound reach the workload can be given, and the range is what a check for existing
// reach into an endpoint's security group has to match a rule against.
func toSpecComputedExternalSubnet(
	subnet *types.Subnet,
	tier string,
	egress string,
) *core.MappingNode {
	computed := toSpecComputedSubnet(subnet, tier)

	if cidrBlock := aws.ToString(subnet.CidrBlock); cidrBlock != "" {
		computed.Fields["cidrBlock"] = core.MappingNodeFromString(cidrBlock)
	}

	if egress != "" {
		computed.Fields["egress"] = core.MappingNodeFromString(egress)
	}

	return computed
}
