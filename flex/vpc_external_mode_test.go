//go:build unit

package flex

import (
	"context"
	"testing"

	"github.com/newstack-cloud/bluelink/libs/blueprint/core"
	"github.com/newstack-cloud/bluelink/libs/blueprint/provider"
	"github.com/newstack-cloud/bluelink/libs/blueprint/schema"
	"github.com/stretchr/testify/suite"
)

type FlexVPCExternalModeSuite struct {
	suite.Suite
}

func TestFlexVPCExternalModeSuite(t *testing.T) {
	suite.Run(t, new(FlexVPCExternalModeSuite))
}

// Reached through the resource's own spec definition rather than the schema builder, so
// the tests exercise what a deployment actually validates against.
func (s *FlexVPCExternalModeSuite) vpcSchema() *provider.ResourceDefinitionsSchema {
	definition, err := VPCResource(nil, nil, nil).GetSpecDefinition(
		context.Background(),
		&provider.ResourceGetSpecDefinitionInput{},
	)
	s.Require().NoError(err)

	return definition.SpecDefinition.Schema
}

func vpcSpec(fields ...any) *schema.Resource {
	return &schema.Resource{Spec: core.MappingNodeFields(fields...)}
}

// Every input that provisions something is invalid wherever the VPC already exists.
func (s *FlexVPCExternalModeSuite) Test_provisioning_inputs_are_rejected_in_both_existing_vpc_modes() {
	vpcSchema := s.vpcSchema()

	for _, field := range []string{
		"preset", "cidrBlock", "enableDNSSupport", "enableDNSHostnames", "region", "tags",
	} {
		attribute, declared := vpcSchema.Attributes[field]
		s.Require().True(declared, "expected a %q input", field)
		s.Require().NotNil(attribute.ValidateFunc, "%q must reject provisioning modes", field)

		for _, mode := range []string{ModeReference, ModeExternal} {
			diagnostics := attribute.ValidateFunc(
				field,
				core.MappingNodeFromString("anything"),
				vpcSpec("mode", core.MappingNodeFromString(mode)),
			)
			s.NotEmpty(diagnostics, "%q must be rejected when mode is %q", field, mode)
		}

		s.Empty(
			attribute.ValidateFunc(
				field,
				core.MappingNodeFromString("anything"),
				vpcSpec("mode", core.MappingNodeFromString(ModeCreate)),
			),
			"%q is how a created VPC is configured, so create mode must accept it", field,
		)
	}
}

// Required is checked against what the blueprint authored rather than against the
// resolved spec, so a field listed there is mandatory even where a default would supply
// it and even where this schema rejects it. With the provisioning inputs listed, no
// spec could satisfy both the list and the modes that reject those inputs, which left
// both existing-VPC modes impossible to author.
func (s *FlexVPCExternalModeSuite) Test_only_the_name_is_required_of_every_mode() {
	required := s.vpcSchema().Required

	s.Equal([]string{"name"}, required)
}

// The declaration is only meaningful for a VPC Bluelink does not own.
func (s *FlexVPCExternalModeSuite) Test_the_external_declaration_is_rejected_in_the_owned_modes() {
	attribute := s.vpcSchema().Attributes["externalNetwork"]
	s.Require().NotNil(attribute)
	s.Require().NotNil(attribute.ValidateFunc)

	for _, mode := range []string{ModeCreate, ModeReference} {
		s.NotEmpty(
			attribute.ValidateFunc(
				"externalNetwork",
				core.MappingNodeFields("vpcId", core.MappingNodeFromString("vpc-123")),
				vpcSpec("mode", core.MappingNodeFromString(mode)),
			),
			"the external declaration must be rejected when mode is %q", mode,
		)
	}
}

// An absent mode defaults to create, so a declaration left alongside it would be
// discarded while a brand new VPC was provisioned. A conflicts-with-a-list check cannot
// catch this, because an absent mode matches no entry in any list.
func (s *FlexVPCExternalModeSuite) Test_the_external_declaration_is_rejected_when_the_mode_is_unset() {
	attribute := s.vpcSchema().Attributes["externalNetwork"]

	diagnostics := attribute.ValidateFunc(
		"externalNetwork",
		core.MappingNodeFields("vpcId", core.MappingNodeFromString("vpc-123")),
		vpcSpec("name", core.MappingNodeFromString("app-network")),
	)

	s.Require().Len(diagnostics, 1)
	s.Contains(diagnostics[0].Message, ModeCreate)
}

// Placement selects subnets by tier, so a subnet in two tiers would decide for itself
// whether a workload placed in it is reachable from the internet.
func (s *FlexVPCExternalModeSuite) Test_a_subnet_declared_in_two_tiers_is_rejected() {
	attribute := s.vpcSchema().Attributes["externalNetwork"]

	diagnostics := attribute.ValidateFunc(
		"externalNetwork",
		core.MappingNodeFields(
			"vpcId", core.MappingNodeFromString("vpc-123"),
			"subnets", core.MappingNodeFields(
				"private", core.MappingNodeFields("ids", core.MappingNodeItems(
					core.MappingNodeFromString("subnet-a"),
					core.MappingNodeFromString("subnet-shared"),
				)),
				"public", core.MappingNodeFields("ids", core.MappingNodeItems(
					core.MappingNodeFromString("subnet-shared"),
				)),
			),
		),
		vpcSpec("mode", core.MappingNodeFromString(ModeExternal)),
	)

	s.Require().Len(diagnostics, 1)
	s.Contains(diagnostics[0].Message, "subnet-shared")
	s.NotContains(diagnostics[0].Message, "subnet-a")
}

// A declaration without the VPC it names identifies nothing.
func (s *FlexVPCExternalModeSuite) Test_external_mode_without_a_declaration_is_rejected_by_the_schema() {
	attribute := s.vpcSchema().Attributes["mode"]
	s.Require().NotNil(attribute.ValidateFunc)

	s.NotEmpty(attribute.ValidateFunc(
		"mode",
		core.MappingNodeFromString(ModeExternal),
		vpcSpec("mode", core.MappingNodeFromString(ModeExternal)),
	))

	s.Empty(attribute.ValidateFunc(
		"mode",
		core.MappingNodeFromString(ModeExternal),
		vpcSpec(
			"mode", core.MappingNodeFromString(ModeExternal),
			"externalNetwork", core.MappingNodeFields(
				"vpcId", core.MappingNodeFromString("vpc-123"),
			),
		),
	))
}

// The declaration is keyed by tier, with each tier carrying its own outbound reach.
func (s *FlexVPCExternalModeSuite) Test_the_declaration_is_keyed_by_tier_with_per_tier_egress() {
	subnets := s.vpcSchema().Attributes["externalNetwork"].Attributes["subnets"]
	s.Require().NotNil(subnets)

	for _, tier := range []string{SubnetTierPrivate, SubnetTierPublic} {
		declared := subnets.Attributes[tier]
		s.Require().NotNil(declared, "expected a %q tier", tier)
		s.NotNil(declared.Attributes["ids"])

		egress := declared.Attributes["egress"]
		s.Require().NotNil(egress, "the %q tier must declare its outbound reach", tier)
		s.Len(egress.AllowedValues, len(egressValues))
	}
}

// Only the identity, and deliberately not the whole declaration. MustRecreate
// propagates from a parent to every descendant, so flagging the object would make
// editing a tier's egress recreate the resource, and the recreate tears down security
// groups that placed workloads still hold.
func (s *FlexVPCExternalModeSuite) Test_only_the_declared_vpc_identity_forces_recreation() {
	declaration := s.vpcSchema().Attributes["externalNetwork"]

	s.False(declaration.MustRecreate, "a tier edit must not recreate the resource")
	s.True(declaration.Attributes["vpcId"].MustRecreate)
	s.False(declaration.Attributes["subnets"].MustRecreate)
}
