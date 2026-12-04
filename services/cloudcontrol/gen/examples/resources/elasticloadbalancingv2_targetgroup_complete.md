A AWS ElasticLoadBalancingV2 TargetGroup configured with the full set of available properties.

```blueprintlang
version "2025-11-02"

resource targetGroup: aws/elasticloadbalancingv2/targetGroup {
    metadata {
        displayName = "AWS ElasticLoadBalancingV2 TargetGroup complete"
    }
    spec {
        healthCheckEnabled = false
        healthCheckIntervalSeconds = 1
        healthCheckPath = "example-health-check-path"
        healthCheckPort = "example-health-check-port"
        healthCheckProtocol = "example-health-check-protocol"
        healthCheckTimeoutSeconds = 1
        healthyThresholdCount = 1
        ipAddressType = "example-ip-address-type"
        matcher = {
            grpcCode = "example-grpc-code",
            httpCode = "example-http-code"
        }
        name = "example-name"
        port = 1
        protocol = "example-protocol"
        protocolVersion = "example-protocol-version"
        tags = [
            {
                key = "example-key",
                value = "example-value"
            }
        ]
        targetControlPort = 1
        targetGroupAttributes = [
            {
                key = "example-key",
                value = "example-value"
            }
        ]
        targetType = "example-target-type"
        targets = [
            {
                availabilityZone = "example-availability-zone",
                id = "example-id",
                port = 1,
                quicServerId = "example-quic-server-id"
            }
        ]
        unhealthyThresholdCount = 1
        vpcId = "example-vpc-id"
    }
}
```

```yaml
version: "2025-11-02"
resources:
    targetGroup:
        type: aws/elasticloadbalancingv2/targetGroup
        metadata:
            displayName: AWS ElasticLoadBalancingV2 TargetGroup complete
        spec:
            healthCheckEnabled: false
            healthCheckIntervalSeconds: 1
            healthCheckPath: example-health-check-path
            healthCheckPort: example-health-check-port
            healthCheckProtocol: example-health-check-protocol
            healthCheckTimeoutSeconds: 1
            healthyThresholdCount: 1
            ipAddressType: example-ip-address-type
            matcher:
                grpcCode: example-grpc-code
                httpCode: example-http-code
            name: example-name
            port: 1
            protocol: example-protocol
            protocolVersion: example-protocol-version
            tags:
                - key: example-key
                  value: example-value
            targetControlPort: 1
            targetGroupAttributes:
                - key: example-key
                  value: example-value
            targetType: example-target-type
            targets:
                - availabilityZone: example-availability-zone
                  id: example-id
                  port: 1
                  quicServerId: example-quic-server-id
            unhealthyThresholdCount: 1
            vpcId: example-vpc-id
```

```javascript
{
  "version": "2025-11-02",
  "resources": {
    "targetGroup": {
      "type": "aws/elasticloadbalancingv2/targetGroup",
      "metadata": {
        "displayName": "AWS ElasticLoadBalancingV2 TargetGroup complete"
      },
      "spec": {
        "healthCheckEnabled": false,
        "healthCheckIntervalSeconds": 1,
        "healthCheckPath": "example-health-check-path",
        "healthCheckPort": "example-health-check-port",
        "healthCheckProtocol": "example-health-check-protocol",
        "healthCheckTimeoutSeconds": 1,
        "healthyThresholdCount": 1,
        "ipAddressType": "example-ip-address-type",
        "matcher": {
          "grpcCode": "example-grpc-code",
          "httpCode": "example-http-code"
        },
        "name": "example-name",
        "port": 1,
        "protocol": "example-protocol",
        "protocolVersion": "example-protocol-version",
        "tags": [
          {
            "key": "example-key",
            "value": "example-value"
          }
        ],
        "targetControlPort": 1,
        "targetGroupAttributes": [
          {
            "key": "example-key",
            "value": "example-value"
          }
        ],
        "targetType": "example-target-type",
        "targets": [
          {
            "availabilityZone": "example-availability-zone",
            "id": "example-id",
            "port": 1,
            "quicServerId": "example-quic-server-id"
          }
        ],
        "unhealthyThresholdCount": 1,
        "vpcId": "example-vpc-id"
      }
    }
  }
}
```
