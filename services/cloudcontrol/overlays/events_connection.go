package overlays

import "github.com/newstack-cloud/bluelink/libs/blueprint/provider"

func init() {
	// An EventBridge connection's AuthParameters is a secret-bearing CloudFormation
	// object that takes exactly one of the API-key, basic or OAuth auth shapes. The
	// generator models it as a typed object with camelCase keys, but blueprints write
	// it with CloudFormation's own keys (ApiKeyAuthParameters, ...), passed through to
	// Cloud Control as they are. Re-typing it as an open map keeps that surface. The
	// description names the keys as blueprints write them, since the generated one
	// uses the camelCase names.
	Register("aws/events/connection", func(schema *provider.ResourceDefinitionsSchema) *provider.ResourceDefinitionsSchema {
		retypeAtPath(schema, "authParameters", func(existing *provider.ResourceDefinitionsSchema) *provider.ResourceDefinitionsSchema {
			return &provider.ResourceDefinitionsSchema{
				Type:  provider.ResourceDefinitionsSchemaTypeMap,
				Label: "Auth Parameters",
				Description: "The authorization parameters for the connection, with CloudFormation's " +
					"keys. Set exactly one of `ApiKeyAuthParameters`, `BasicAuthParameters` or " +
					"`OAuthParameters`.",
				Nullable: true,
			}
		})
		return schema
	})
}
