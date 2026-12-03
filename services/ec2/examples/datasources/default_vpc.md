Look up the default VPC of a region and export its ID and the IDs of its default subnets.

```blueprintlang
version "2025-11-02"

data defaultNetwork: aws/ec2/defaultVpc {
    filter "region" == "us-east-1"

    export vpcId: string
    export subnetIds: array
    export availabilityZones: array
}

export defaultVpcId: string {
    field = datasources.defaultNetwork.vpcId
}

export defaultSubnetIds: array {
    field = datasources.defaultNetwork.subnetIds
}
```

```yaml
version: 2025-11-02

datasources:
  defaultNetwork:
    type: aws/ec2/defaultVpc
    filter:
      field: region
      operator: "="
      search: us-east-1
    exports:
      vpcId:
        type: string
      subnetIds:
        type: array
      availabilityZones:
        type: array

exports:
  defaultVpcId:
    type: string
    field: datasources.defaultNetwork.vpcId
  defaultSubnetIds:
    type: array
    field: datasources.defaultNetwork.subnetIds
```

```javascript
{
  "version": "2025-11-02",
  "datasources": {
    "defaultNetwork": {
      "type": "aws/ec2/defaultVpc",
      "filter": {
        "field": "region",
        "operator": "=",
        "search": "us-east-1"
      },
      "exports": {
        "vpcId": {
          "type": "string"
        },
        "subnetIds": {
          "type": "array"
        },
        "availabilityZones": {
          "type": "array"
        }
      }
    }
  },
  "exports": {
    "defaultVpcId": {
      "type": "string",
      "field": "datasources.defaultNetwork.vpcId"
    },
    "defaultSubnetIds": {
      "type": "array",
      "field": "datasources.defaultNetwork.subnetIds"
    }
  }
}
```
