package ec2

import "github.com/newstack-cloud/bluelink/libs/blueprint/provider"

func defaultVpcDataSourceSchema() map[string]*provider.DataSourceSpecSchema {
	return map[string]*provider.DataSourceSpecSchema{
		"vpcId": {
			Label:       "VPC ID",
			Type:        provider.DataSourceSpecTypeString,
			Description: "The ID of the default VPC.",
			Nullable:    false,
		},
		"cidrBlock": {
			Label:       "CIDR Block",
			Type:        provider.DataSourceSpecTypeString,
			Description: "The primary IPv4 CIDR block of the default VPC.",
			Nullable:    false,
		},
		"subnetIds": {
			Label: "Subnet IDs",
			Type:  provider.DataSourceSpecTypeArray,
			Description: "The IDs of the default subnets of the default VPC, sorted by availability zone " +
				"name, so that subnetIds[i] is in availabilityZones[i].",
			Items: &provider.DataSourceSpecSchema{
				Label:       "Subnet ID",
				Type:        provider.DataSourceSpecTypeString,
				Description: "The ID of a default subnet.",
			},
			Nullable: false,
		},
		"availabilityZones": {
			Label:       "Availability Zones",
			Type:        provider.DataSourceSpecTypeArray,
			Description: "The availability zone of each default subnet, in the same order as subnetIds.",
			Items: &provider.DataSourceSpecSchema{
				Label:       "Availability Zone",
				Type:        provider.DataSourceSpecTypeString,
				Description: "The name of the availability zone of a default subnet.",
			},
			Nullable: false,
		},
	}
}
