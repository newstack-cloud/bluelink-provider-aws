package flex

import (
	"github.com/newstack-cloud/bluelink/libs/blueprint/core"
	"github.com/newstack-cloud/bluelink/libs/blueprint/provider"
)

func vpcResourceSchema() *provider.ResourceDefinitionsSchema {
	presetDescription, _ := descriptions.ReadFile("resources/vpc_preset.md")

	return &provider.ResourceDefinitionsSchema{
		Type:        provider.ResourceDefinitionsSchemaTypeObject,
		Label:       "FlexVPCDefinition",
		Description: "The definition of an AWS Flex VPC.",
		// Only the name. Required is checked against what the blueprint authored rather
		// than against the resolved spec, so listing a field here makes it mandatory even
		// where a default would supply it and even where this schema rejects it. With
		// preset, cidrBlock and region listed, no spec could satisfy both this list and
		// the modes that reject those three.
		Required: []string{"name"},
		Attributes: map[string]*provider.ResourceDefinitionsSchema{
			"name": {
				Type: provider.ResourceDefinitionsSchemaTypeString,
				Description: "The name of the flex VPC that will be unique in the target AWS account. " +
					"This will be attached as a tag to the concrete AWS VPC and associated resources.",
				FormattedDescription: "The name of the flex VPC that will be unique in the target AWS account. " +
					"This will be attached as a tag to the concrete AWS VPC and associated resources. " +
					"The format for the tag is `bluelink:flex-vpc:name={name}`.",
				MustRecreate: true,
			},
			"mode": {
				Type: provider.ResourceDefinitionsSchemaTypeString,
				Description: "The mode of the flex VPC resource. This can be one of \"create\" or \"reference\". " +
					"\"create\" is used for when the flex VPC will be created in the AWS account. " +
					"\"reference\" is used when the flex VPC definition will be a reference to an existing VPC (and related resources) in the AWS account. " +
					"The default value is \"create\".",
				FormattedDescription: "The mode of the flex VPC resource. " +
					"This can be one of the following values: " +
					"- `create`: The flex VPC will be created in the AWS account. \n" +
					"- `reference`: The flex VPC definition will be a reference to an existing VPC (and related resources) in the AWS account.\n" +
					"- `external`: The flex VPC definition points at a VPC that Bluelink did not create and does not own. " +
					"Its topology is declared through `externalNetwork` rather than discovered from tags, and nothing is provisioned. " +
					"Only the network identities that placed workloads need are created, and only those are removed on destroy.\n" +
					"The default value is `create`.",
				MustRecreate: true,
				Default:      core.MappingNodeFromString(ModeCreate),
				AllowedValues: []*core.MappingNode{
					core.MappingNodeFromString(ModeCreate),
					core.MappingNodeFromString(ModeReference),
					core.MappingNodeFromString(ModeExternal),
				},
				// externalNetwork is what identifies and describes an external VPC, so
				// it has to be present in that mode. The schema's Required list cannot
				// say so, since the field is invalid in every other mode.
				ValidateFunc: requiredInMode(ModeExternal, "$.externalNetwork", "externalNetwork"),
			},
			"externalNetwork": {
				Type:  provider.ResourceDefinitionsSchemaTypeObject,
				Label: "ExternalNetwork",
				Description: "The identity and topology of a VPC that Bluelink did not create. " +
					"Only valid when \"mode\" is \"external\", and required there. " +
					"Declared rather than discovered because an external VPC carries none of the " +
					"tags the other modes resolve a topology from, and the two facts that matter " +
					"cannot be read back from the API with any confidence: which subnets are the " +
					"private tier, and whether outbound internet actually works.",
				Nullable: true,
				// Deliberately not MustRecreate on the object. MustRecreate propagates from a
				// parent to every descendant, so flagging the declaration would make editing a
				// tier's egress, or adding one subnet to a tier, recreate the resource. The
				// recreate tears down the security groups placed workloads are using, which the
				// workloads still hold, so the teardown cannot complete. Only the identity below
				// warrants it.
				ValidateFunc: validateExternalNetwork,
				Attributes: map[string]*provider.ResourceDefinitionsSchema{
					"vpcId": {
						Type: provider.ResourceDefinitionsSchemaTypeString,
						Description: "The ID of the existing VPC, which is its identity in this mode. " +
							"The \"name\" field is a label used to tag what Bluelink creates inside it, " +
							"and is not used to locate it.",
						// Changing which VPC an application is placed in is not an in-place
						// update: everything Bluelink created lives in the old one.
						MustRecreate: true,
					},
					"subnets": {
						Type:  provider.ResourceDefinitionsSchemaTypeObject,
						Label: "ExternalSubnetTiers",
						Description: "The subnets of the external VPC, keyed by tier. Keyed by tier " +
							"rather than by subnet name, which is how a discovered topology is keyed, " +
							"because tier is the only thing placement consumes. Either tier may be " +
							"omitted; a workload that selects a tier which is not declared is an " +
							"error rather than a fallback to the other.",
						Attributes: map[string]*provider.ResourceDefinitionsSchema{
							"private": externalSubnetTierSchema(SubnetTierPrivate),
							"public":  externalSubnetTierSchema(SubnetTierPublic),
						},
					},
				},
			},
			"preset": {
				Type:                 provider.ResourceDefinitionsSchemaTypeString,
				Description:          vpcResourcePresetDescription,
				FormattedDescription: string(presetDescription),
				MustRecreate:         true,
				Default:              core.MappingNodeFromString("standard"),
				AllowedValues: []*core.MappingNode{
					core.MappingNodeFromString("standard"),
					core.MappingNodeFromString("public"),
					core.MappingNodeFromString("isolated"),
					core.MappingNodeFromString("light"),
					core.MappingNodeFromString("light-public"),
				},
				ValidateFunc: conflictsWithModeIn(existingVPCModes...),
			},
			"cidrBlock": {
				Type: provider.ResourceDefinitionsSchemaTypeString,
				Description: "The CIDR block of the flex VPC. \n" +
					"This is the IPv4 address range for the VPC. \n" +
					"The CIDR block must be large enough to accommodate the number of subnets specified in the preset.",
				FormattedDescription: "The CIDR block of the flex VPC. \n" +
					"This is the IPv4 address range for the VPC. \n" +
					"The CIDR block must be large enough to accommodate the number of subnets specified in the preset.",
				MustRecreate: true,
				Default:      core.MappingNodeFromString("10.0.0.0/16"),
				ValidateFunc: conflictsWithModeIn(existingVPCModes...),
			},
			"enableDNSSupport": {
				Type: provider.ResourceDefinitionsSchemaTypeBoolean,
				Description: "Indicates whether DNS resolution is supported for the VPC. If enabled, queries to the " +
					"Amazon provided DNS server at the 169.254.169.253 IP address, or the reserved IP address at the base of the " +
					"VPC network range \"plus two\" succeed. If disabled, the Amazon provided DNS service in the VPC that resolves " +
					"public DNS hostnames to IP addresses is not enabled. Enabled by default.",
				FormattedDescription: "Indicates whether DNS resolution is supported for the VPC. If enabled, queries to the " +
					"Amazon provided DNS server at the 169.254.169.253 IP address, or the reserved IP address at the base of the " +
					"VPC network range \"plus two\" succeed. If disabled, the Amazon provided DNS service in the VPC that resolves " +
					"public DNS hostnames to IP addresses is not enabled. Enabled by default. For more information, see [DNS attributes in your VPC.](https://docs.aws.amazon.com/vpc/latest/userguide/vpc-dns.html#vpc-dns-support)",
				MustRecreate: false,
				Default:      core.MappingNodeFromBool(true),
				ValidateFunc: conflictsWithModeIn(existingVPCModes...),
			},
			"enableDNSHostnames": {
				Type: provider.ResourceDefinitionsSchemaTypeBoolean,
				Description: "Indicates whether the instances launched in the VPC get DNS hostnames. " +
					"If enabled, instances in the VPC get DNS hostnames; otherwise, they do not. " +
					"Disabled by default for nondefault VPCs. You will want to enable DNS hostnames if you intend to use VPC endpoints " +
					"to connect to AWS services using the public host names that SDKs use to connect to the services by default.",
				FormattedDescription: "Indicates whether the instances launched in the VPC get DNS hostnames. " +
					"If enabled, instances in the VPC get DNS hostnames; otherwise, they do not. " +
					"Disabled by default for nondefault VPCs. For more information, see [DNS attributes in your VPC.](https://docs.aws.amazon.com/vpc/latest/userguide/vpc-dns.html#vpc-dns-hostnames)\n" +
					"You will want to enable DNS hostnames if you intend to use VPC endpoints " +
					"to connect to AWS services using the public host names that SDKs use to connect to the services by default.",
				MustRecreate: false,
				Default:      core.MappingNodeFromBool(false),
				ValidateFunc: conflictsWithModeIn(existingVPCModes...),
			},
			"region": {
				Type: provider.ResourceDefinitionsSchemaTypeString,
				Description: "The region of the flex VPC. \n" +
					"This is the region where the flex VPC will be created. \n" +
					"The fallback value is the region of the current deployment.",
				FormattedDescription: "The region of the flex VPC. \n" +
					"This is the region where the flex VPC will be created. \n" +
					"The fallback value is the region of the current deployment.",
				Examples: []*core.MappingNode{
					core.MappingNodeFromString("us-east-1"),
				},
				MustRecreate: true,
				ValidateFunc: conflictsWithModeIn(existingVPCModes...),
			},
			"tags": {
				Type: provider.ResourceDefinitionsSchemaTypeMap,
				Description: "The tags of the flex VPC. \n" +
					"This is the tags that will be attached to the flex VPC and associated resources.",
				FormattedDescription: "The tags of the flex VPC. \n" +
					"This is the tags that will be attached to the flex VPC and associated resources.",
				Examples: []*core.MappingNode{
					core.MappingNodeFields(
						"bluelink:flex-vpc:name", core.ScalarFromString("my-flex-vpc"),
					),
				},
				MustRecreate: false,
				ValidateFunc: conflictsWithModeIn(existingVPCModes...),
			},

			// Computed fields.
			// Apart from the VPC ID, all the other computed fields are tracked for drift detection
			// to allow for detecting changes to the core network infrastructure resources created
			// for a flex VPC (subnets, route tables, security groups, network ACLs, gateways).
			"vpcId": {
				Type: provider.ResourceDefinitionsSchemaTypeString,
				Description: "The ID of the concrete AWS VPC. Created in \"create\" mode, " +
					"discovered in \"reference\" mode, and in \"external\" mode the ID the " +
					"blueprint declared in \"externalNetwork\".",
				Computed: true,
			},
			"subnets": {
				Type: provider.ResourceDefinitionsSchemaTypeMap,
				Description: "A map of the subnets of the VPC, keyed by the subnet's name in " +
					"\"create\" and \"reference\" mode, and by its ID in \"external\" mode, where " +
					"there is no name tag to key on and the ID is the only name the blueprint " +
					"gave it.",
				Computed:   true,
				TrackDrift: true,
				MapValues: &provider.ResourceDefinitionsSchema{
					Type:        provider.ResourceDefinitionsSchemaTypeObject,
					Label:       "SubnetInfo",
					Description: "Basic information about the subnet.",
					Attributes: map[string]*provider.ResourceDefinitionsSchema{
						"id": {
							Type:        provider.ResourceDefinitionsSchemaTypeString,
							Description: "The ID of the subnet.",
						},
						"availabilityZone": {
							Type:        provider.ResourceDefinitionsSchemaTypeString,
							Description: "The availability zone of the subnet.",
						},
						"ipv6CidrBlock": {
							Type: provider.ResourceDefinitionsSchemaTypeString,
							Description: "The IPv6 CIDR block associated with the subnet. Only present " +
								"for dual-stack subnets. Links that place resources in the VPC use this " +
								"to decide whether the placed resource can be given outbound IPv6.",
						},
						"subnetType": {
							Type:        provider.ResourceDefinitionsSchemaTypeString,
							Description: "The tier of the subnet, either \"public\" or \"private\". Links that place resources in the VPC use this to select subnets by tier.",
							AllowedValues: []*core.MappingNode{
								core.MappingNodeFromString(SubnetTierPublic),
								core.MappingNodeFromString(SubnetTierPrivate),
							},
						},
						"cidrBlock": {
							Type: provider.ResourceDefinitionsSchemaTypeString,
							Description: "The IPv4 CIDR block of the subnet. Only present in " +
								"\"external\" mode, where a check for whether a workload can already " +
								"reach a VPC endpoint has to match the subnet's range against the " +
								"rules on a security group the VPC's owner controls.",
						},
						"egress": {
							Type: provider.ResourceDefinitionsSchemaTypeString,
							Description: "The outbound reach this subnet's tier provides, as declared " +
								"in \"externalNetwork\". Only present in \"external\" mode: in the other " +
								"modes outbound reach is derived from the gateways this resource " +
								"created, which is what \"gateways\" reports. Links that place a " +
								"workload read this to decide what egress the workload can be given.",
							AllowedValues: []*core.MappingNode{
								core.MappingNodeFromString(EgressInternet),
								core.MappingNodeFromString(EgressNone),
							},
						},
					},
				},
			},
			"privateSubnetIds": {
				Type: provider.ResourceDefinitionsSchemaTypeArray,
				Description: "The IDs of the private-tier subnets, ordered by availability zone. " +
					"Directly referenceable for placing resources in the private tier, such as the " +
					"subnetIds of an ElastiCache or RDS subnet group. " +
					"The \"standard\" and \"isolated\" presets provide 3 private subnets across 3 distinct " +
					"availability zones, satisfying services that require subnets in at least 2 zones " +
					"(such as RDS subnet groups and RDS Proxy). " +
					"The \"light\" preset provides a single private subnet in one availability zone, which does " +
					"not satisfy those services. " +
					"For presets without private subnets (\"public\", \"light-public\"), this is an empty list. " +
					"In \"reference\" mode, this reflects the referenced VPC's private-tagged subnets with no guaranteed minimum. " +
					"In \"external\" mode, it reflects the subnets declared in the private tier of \"externalNetwork\", also with no " +
					"guaranteed minimum, and a declared subnet that no longer exists is reported as gone rather than failing the deploy.",
				Computed:   true,
				TrackDrift: true,
				Items: &provider.ResourceDefinitionsSchema{
					Type:        provider.ResourceDefinitionsSchemaTypeString,
					Description: "The ID of a private-tier subnet.",
				},
			},
			"publicSubnetIds": {
				Type: provider.ResourceDefinitionsSchemaTypeArray,
				Description: "The IDs of the public-tier subnets, ordered by availability zone. " +
					"Directly referenceable for placing resources in the public tier. " +
					"The \"standard\" and \"public\" presets provide 3 public subnets across 3 distinct " +
					"availability zones; the \"light\" and \"light-public\" presets provide a single public subnet. " +
					"For the \"isolated\" preset, this is an empty list. " +
					"In \"reference\" mode, this reflects the referenced VPC's public-tagged subnets with no guaranteed minimum. " +
					"In \"external\" mode, it reflects the subnets declared in the public tier of \"externalNetwork\", also with no " +
					"guaranteed minimum.",
				Computed:   true,
				TrackDrift: true,
				Items: &provider.ResourceDefinitionsSchema{
					Type:        provider.ResourceDefinitionsSchemaTypeString,
					Description: "The ID of a public-tier subnet.",
				},
			},
			"routeTables": {
				Type: provider.ResourceDefinitionsSchemaTypeArray,
				Description: "A list of the route tables that will be created or referenced. " +
					"Always empty in \"external\" mode: the route tables of a VPC Bluelink did not " +
					"create belong to whoever built it, and nothing here creates, changes or " +
					"removes any of them, so this resource does not speak for them.",
				Computed:   true,
				TrackDrift: true,
				Items: &provider.ResourceDefinitionsSchema{
					Type:        provider.ResourceDefinitionsSchemaTypeObject,
					Label:       "RouteTableInfo",
					Description: "Basic information about the route table.",
					Attributes: map[string]*provider.ResourceDefinitionsSchema{
						"id": {
							Type:        provider.ResourceDefinitionsSchemaTypeString,
							Description: "The ID of the route table.",
						},
						"subnetIds": {
							Type:        provider.ResourceDefinitionsSchemaTypeArray,
							Description: "The subnet IDs associated with this route table.",
							Items: &provider.ResourceDefinitionsSchema{
								Type:        provider.ResourceDefinitionsSchemaTypeString,
								Description: "The ID of a subnet associated with this route table.",
							},
						},
					},
				},
			},
			"securityGroups": {
				Type:                 provider.ResourceDefinitionsSchemaTypeArray,
				Description:          vpcResourceSecurityGroupsDescription,
				FormattedDescription: vpcResourceSecurityGroupsDescription,
				MustRecreate:         false,
				Nullable:             true,
				Items: &provider.ResourceDefinitionsSchema{
					Type: provider.ResourceDefinitionsSchemaTypeString,
					Description: "A name for the group, unique within this VPC. It is the key " +
						"the group is exposed under in securityGroupIdsByName.",
				},
			},
			"securityGroupIdsByName": {
				Type: provider.ResourceDefinitionsSchemaTypeMap,
				Description: "The ID of the security group created for each name in securityGroups, " +
					"keyed by that name. A resource in the VPC references one of these from its own " +
					"security group field, and the link between a workload and that resource pairs " +
					"the two groups.",
				Computed:   true,
				TrackDrift: true,
				MapValues: &provider.ResourceDefinitionsSchema{
					Type:        provider.ResourceDefinitionsSchemaTypeString,
					Description: "The ID of the named security group.",
				},
			},
			"securityGroupIds": {
				Type: provider.ResourceDefinitionsSchemaTypeArray,
				Description: "A list of the security groups that will be created or referenced. " +
					"This is the VPC's own base group, which every caller in the VPC shares. " +
					"Always empty in \"external\" mode, where nothing creates one: adopting a " +
					"group the VPC's owner made would hand callers reach that was never granted " +
					"to them. Reference \"securityGroupIdsByName\" instead, which is populated in " +
					"every mode.",
				Computed:   true,
				TrackDrift: true,
				Items: &provider.ResourceDefinitionsSchema{
					Type:        provider.ResourceDefinitionsSchemaTypeString,
					Description: "The ID of the security group.",
				},
			},
			"networkAcls": {
				Type: provider.ResourceDefinitionsSchemaTypeMap,
				Description: "A map of the network ACLs that will be created or referenced. " +
					"Always empty in \"external\" mode, for the same reason as \"routeTables\".",
				Computed:   true,
				TrackDrift: true,
				MapValues: &provider.ResourceDefinitionsSchema{
					Type:        provider.ResourceDefinitionsSchemaTypeObject,
					Label:       "NetworkAclInfo",
					Description: "Basic information about the network ACL.",
					Attributes: map[string]*provider.ResourceDefinitionsSchema{
						"id": {
							Type:        provider.ResourceDefinitionsSchemaTypeString,
							Description: "The ID of the network ACL.",
						},
						"subnetIds": {
							Type:        provider.ResourceDefinitionsSchemaTypeArray,
							Description: "The subnet IDs associated with this network ACL.",
							Items: &provider.ResourceDefinitionsSchema{
								Type:        provider.ResourceDefinitionsSchemaTypeString,
								Description: "The ID of a subnet associated with this network ACL.",
							},
						},
					},
				},
			},
			"gateways": {
				Type: provider.ResourceDefinitionsSchemaTypeObject,
				Description: "A structure containing internet and NAT gateways that will be created " +
					"or referenced. Reports no gateways in \"external\" mode, where they belong to " +
					"whoever built the VPC. What a workload placed there may reach outbound comes " +
					"from the \"egress\" declared on its subnet's tier instead.",
				Computed:   true,
				TrackDrift: true,
				Required:   []string{"natGateways"},
				Attributes: map[string]*provider.ResourceDefinitionsSchema{
					"internetGatewayId": {
						Type: provider.ResourceDefinitionsSchemaTypeString,
						Description: "The ID of the internet gateway. Absent for presets that " +
							"provision no public subnets, such as the isolated preset.",
					},
					"egressOnlyInternetGatewayId": {
						Type: provider.ResourceDefinitionsSchemaTypeString,
						Description: "The ID of the egress-only internet gateway that carries outbound " +
							"IPv6 traffic from private subnets. Only present for presets whose private " +
							"subnets route to the internet.",
					},
					"natGateways": {
						Type:        provider.ResourceDefinitionsSchemaTypeArray,
						Description: "A list of NAT gateways.",
						Items: &provider.ResourceDefinitionsSchema{
							Type:        provider.ResourceDefinitionsSchemaTypeObject,
							Label:       "NATGatewayInfo",
							Description: "Basic information about the NAT gateway.",
							Attributes: map[string]*provider.ResourceDefinitionsSchema{
								"id": {
									Type:        provider.ResourceDefinitionsSchemaTypeString,
									Description: "The ID of the NAT gateway.",
								},
								"elasticIpId": {
									Type:        provider.ResourceDefinitionsSchemaTypeString,
									Description: "The ID of the elastic IP associated with this NAT gateway.",
								},
								"inPublicSubnetId": {
									Type:        provider.ResourceDefinitionsSchemaTypeString,
									Description: "The ID of the subnet where this NAT gateway is located.",
								},
								"forPrivateSubnetId": {
									Type:        provider.ResourceDefinitionsSchemaTypeString,
									Description: "The ID of the private subnet that the NAT gateway is has been created for.",
								},
							},
						},
					},
				},
			},
		},
	}
}

const vpcResourceSecurityGroupsDescription = `
Names of empty security groups to create in this VPC, for resources that need an identity of their
own within it.

A database or cache in the VPC references one of these groups from its own spec, through
` + "`securityGroupIdsByName`" + `. The link between a workload and that resource then opens a path
between the workload's group and this one, on the port the resource listens on.

Each name gets a group of its own so that reach is granted per resource rather than to everything in
the VPC. Two databases sharing a group means a workload linked to one of them can reach the other on
the same port, whether or not it is linked to it.

The groups are created empty and stay that way unless a link opens something on them. The VPC never
writes rules of its own.
`

const vpcResourcePresetDescription = `
The preset of the flex VPC resource.
This can be one of the following values:
- standard: A multi-AZ VPC with public and private subnets in 3 availability zones (AZs) for high availability and fault tolerance. That is 3 public subnets and 3 private subnets in total, each with a unique, non-overlapping CIDR block.
- public: A multi-AZ VPC with only public subnets in 3 availability zones (AZs) for high availability and fault tolerance. That is 3 public subnets in total, each with a unique, non-overlapping CIDR block.
- isolated: A multi-AZ VPC with only private subnets in 3 availability zones (AZs) for high availability and fault tolerance. That is 3 private subnets in total, each with a unique, non-overlapping CIDR block.
- light: A VPC with a public and a private subnet in a single availability zone, with a NAT gateway for the private subnet. This is a single-AZ equivalent of the "standard" preset, for workloads that do not need multi-AZ redundancy. Single-AZ private subnets do not satisfy services that require subnets in at least two availability zones, such as RDS subnet groups and RDS Proxy.
- light-public: A VPC with only a public subnet in a single availability zone. This is the most cost-effective option for a VPC that does not require private subnets for resources. The cost savings are primarily due to the fact that a NAT gateway is not required.
`
