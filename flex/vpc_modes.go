package flex

import (
	"fmt"
	"slices"
	"sort"
	"strings"

	"github.com/newstack-cloud/bluelink/libs/blueprint/core"
	"github.com/newstack-cloud/bluelink/libs/blueprint/provider"
	"github.com/newstack-cloud/bluelink/libs/blueprint/schema"
)

const (
	// ModeCreate is the mode in which this resource provisions the VPC and everything
	// its preset calls for.
	ModeCreate = "create"
	// ModeReference is the mode in which the VPC was created by another blueprint and
	// is resolved by the bluelink:flex-vpc:name tag, so its subnets, tiers and groups
	// are all discoverable from tags Bluelink itself wrote.
	ModeReference = "reference"
	// ModeExternal is the mode in which the VPC was not created by Bluelink and is not
	// owned by it. None of those tags exist on it, so its topology is declared rather
	// than discovered, and nothing about it is provisioned.
	ModeExternal = "external"
)

// Modes in which the VPC already exists and is not provisioned here.
var existingVPCModes = []string{ModeReference, ModeExternal}

func conflictsWithModeIn(
	modes ...string,
) func(string, *core.MappingNode, *schema.Resource) []*core.Diagnostic {
	return func(
		fieldName string,
		value *core.MappingNode,
		resource *schema.Resource,
	) []*core.Diagnostic {
		modeValue, _ := core.GetPathValue(
			"$.mode",
			resource.Spec,
			core.MappingNodeMaxTraverseDepth,
		)
		mode := core.StringValue(modeValue)
		if !slices.Contains(modes, mode) {
			return nil
		}

		return []*core.Diagnostic{{
			Level: core.DiagnosticLevelError,
			Message: fmt.Sprintf(
				"%q cannot be set when \"mode\" has a value of %q, as the VPC already "+
					"exists and is not provisioned by this resource.",
				fieldName, mode,
			),
		}}
	}
}

// Checks the external network declaration at author time: that it is only set in
// external mode, and that no subnet is declared in two tiers at once.
//
// The tier check is here as well as in the parse so an author hears about it from their
// own editor rather than from a deployment. Subnet IDs that are still substitutions at
// this point read as empty and are skipped, which is why the parse keeps its own check.
func validateExternalNetwork(
	fieldName string,
	value *core.MappingNode,
	resource *schema.Resource,
) []*core.Diagnostic {
	if diagnostics := onlyValidInMode(ModeExternal)(
		fieldName, value, resource,
	); len(diagnostics) > 0 {
		return diagnostics
	}

	overlapping := declaredSubnetTierOverlap(value)
	if len(overlapping) == 0 {
		return nil
	}

	return []*core.Diagnostic{{
		Level: core.DiagnosticLevelError,
		Message: fmt.Sprintf(
			"%s is declared in more than one subnet tier, and a subnet belongs to "+
				"exactly one tier. Placement selects subnets by tier, so a subnet in both "+
				"would decide for itself whether a workload placed in it is reachable from "+
				"the internet.",
			joinQuoted(overlapping),
		),
	}}
}

func declaredSubnetTierOverlap(declaration *core.MappingNode) []string {
	inPublic := map[string]bool{}
	for _, subnetID := range declaredTierSubnetIDs(declaration, SubnetTierPublic) {
		inPublic[subnetID] = true
	}

	overlapping := []string{}
	for _, subnetID := range declaredTierSubnetIDs(declaration, SubnetTierPrivate) {
		if inPublic[subnetID] {
			overlapping = append(overlapping, subnetID)
		}
	}
	sort.Strings(overlapping)

	return overlapping
}

func declaredTierSubnetIDs(declaration *core.MappingNode, tier string) []string {
	ids, _ := core.GetPathValue(
		fmt.Sprintf("$.subnets.%s.ids", tier),
		declaration,
		core.MappingNodeMaxTraverseDepth,
	)
	if ids == nil {
		return nil
	}

	subnetIDs := []string{}
	for _, item := range ids.Items {
		if subnetID := core.StringValue(item); subnetID != "" {
			subnetIDs = append(subnetIDs, subnetID)
		}
	}

	return subnetIDs
}

// Reports a field set anywhere other than the one mode it is meaningful in,
// including where "mode" is absent.
//
// A conflicts-with-a-list check cannot say this. An absent mode matches no entry in
// any list, so the field passes validation and is then ignored by whichever mode the
// default selects, which for this resource means provisioning a brand new VPC while
// the declaration pointing at an existing one is silently discarded.
func onlyValidInMode(
	mode string,
) func(string, *core.MappingNode, *schema.Resource) []*core.Diagnostic {
	return func(
		fieldName string,
		value *core.MappingNode,
		resource *schema.Resource,
	) []*core.Diagnostic {
		modeValue, _ := core.GetPathValue(
			"$.mode", resource.Spec, core.MappingNodeMaxTraverseDepth,
		)
		authored := core.StringValue(modeValue)
		if authored == mode {
			return nil
		}

		if authored == "" {
			return []*core.Diagnostic{{
				Level: core.DiagnosticLevelError,
				Message: fmt.Sprintf(
					"%q can only be set when \"mode\" is %q, and \"mode\" is not set, so it "+
						"takes its default of %q.",
					fieldName, mode, ModeCreate,
				),
			}}
		}

		return []*core.Diagnostic{{
			Level: core.DiagnosticLevelError,
			Message: fmt.Sprintf(
				"%q can only be set when \"mode\" is %q, and it is %q.",
				fieldName, mode, authored,
			),
		}}
	}
}

// Reports a field that is only meaningful in one mode and has to
// be set there. The schema's own Required list cannot express it, since the
// field is invalid in the other modes.
func requiredInMode(
	mode string,
	fieldPath string,
	fieldName string,
) func(string, *core.MappingNode, *schema.Resource) []*core.Diagnostic {
	return func(
		_ string,
		_ *core.MappingNode,
		resource *schema.Resource,
	) []*core.Diagnostic {
		modeValue, _ := core.GetPathValue(
			"$.mode", resource.Spec, core.MappingNodeMaxTraverseDepth,
		)
		if core.StringValue(modeValue) != mode {
			return nil
		}

		fieldValue, _ := core.GetPathValue(
			fieldPath, resource.Spec, core.MappingNodeMaxTraverseDepth,
		)
		if !core.IsNilMappingNode(fieldValue) {
			return nil
		}

		return []*core.Diagnostic{{
			Level: core.DiagnosticLevelError,
			Message: fmt.Sprintf(
				"%q must be set when \"mode\" is %q, as it is what identifies the VPC.",
				fieldName, mode,
			),
		}}
	}
}

const (
	// SubnetTierPrivate is the tier of a subnet whose workloads are not reachable from
	// the internet. It and SubnetTierPublic are the only tiers placement consumes,
	// which is why an external VPC's subnets are declared by tier rather than by
	// subnet name as the discovered form is keyed.
	SubnetTierPrivate = "private"
	// SubnetTierPublic is the tier of a subnet whose workloads may be given a public
	// address.
	SubnetTierPublic = "public"
)

const (
	// EgressInternet declares that a tier's topology carries outbound traffic to the
	// internet. Declared rather than discovered because it is not derivable with any
	// confidence from outside: a NAT gateway in a route table is necessary and not
	// sufficient, and centralised egress over a transit gateway presents as a plain
	// route to that gateway.
	EgressInternet = "internet"
	// EgressNone declares that a tier's topology carries no outbound traffic beyond
	// the VPC.
	EgressNone = "none"
)

var egressValues = []string{EgressInternet, EgressNone}

func joinQuoted(values []string) string {
	quoted := make([]string, 0, len(values))
	for _, value := range values {
		quoted = append(quoted, fmt.Sprintf("%q", value))
	}

	return strings.Join(quoted, ", ")
}

func externalSubnetTierSchema(tier string) *provider.ResourceDefinitionsSchema {
	return &provider.ResourceDefinitionsSchema{
		Type:  provider.ResourceDefinitionsSchemaTypeObject,
		Label: "ExternalSubnetTier",
		Description: fmt.Sprintf(
			"The %s subnets of the external VPC and the outbound reach they provide.", tier,
		),
		Nullable: true,
		Attributes: map[string]*provider.ResourceDefinitionsSchema{
			"ids": {
				Type:        provider.ResourceDefinitionsSchemaTypeArray,
				Description: fmt.Sprintf("The IDs of the %s subnets.", tier),
				Items: &provider.ResourceDefinitionsSchema{
					Type: provider.ResourceDefinitionsSchemaTypeString,
				},
			},
			"egress": {
				Type: provider.ResourceDefinitionsSchemaTypeString,
				Description: fmt.Sprintf(
					"What outbound reach this tier's topology provides, one of %s. Declared "+
						"because it is not derivable from outside, for example, a NAT gateway in a route "+
						"table is necessary and not sufficient, and a centralised egress VPC "+
						"reached over a transit gateway attachment presents as a plain route "+
						"to a transit gateway.",
					joinQuoted(egressValues),
				),
				AllowedValues: []*core.MappingNode{
					core.MappingNodeFromString(EgressInternet),
					core.MappingNodeFromString(EgressNone),
				},
			},
		},
	}
}
