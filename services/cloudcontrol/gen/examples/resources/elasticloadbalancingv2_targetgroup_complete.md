A complete AWS ElasticLoadBalancingV2 TargetGroup that routes HTTP traffic on port 8080 to IP targets, with health check settings, a 200-299 success matcher, a deregistration delay, one registered target and tags.

```blueprintlang
version "2025-11-02"

resource targetGroup: aws/elasticloadbalancingv2/targetGroup {
    metadata {
        displayName = "Orders API targets"
    }
    spec {
        targetType = "ip"
        protocol = "HTTP"
        protocolVersion = "HTTP1"
        port = 8080
        vpcId = "vpc-0a1b2c3d4e5f60001"
        healthCheckPath = "/health"
        healthCheckIntervalSeconds = 15
        healthCheckTimeoutSeconds = 5
        healthyThresholdCount = 3
        unhealthyThresholdCount = 2
        matcher = {
            httpCode = "200-299"
        }
        targetGroupAttributes = [
            {
                key = "deregistration_delay.timeout_seconds",
                value = "30"
            }
        ]
        targets = [
            {
                id = "10.0.1.15",
                port = 8080
            }
        ]
        tags = [
            {
                key = "service",
                value = "orders"
            }
        ]
    }
}
```

```yaml
version: "2025-11-02"
resources:
    targetGroup:
        type: aws/elasticloadbalancingv2/targetGroup
        metadata:
            displayName: Orders API targets
        spec:
            targetType: ip
            protocol: HTTP
            protocolVersion: HTTP1
            port: 8080
            vpcId: vpc-0a1b2c3d4e5f60001
            healthCheckPath: /health
            healthCheckIntervalSeconds: 15
            healthCheckTimeoutSeconds: 5
            healthyThresholdCount: 3
            unhealthyThresholdCount: 2
            matcher:
                httpCode: 200-299
            targetGroupAttributes:
                - key: deregistration_delay.timeout_seconds
                  value: "30"
            targets:
                - id: 10.0.1.15
                  port: 8080
            tags:
                - key: service
                  value: orders
```

```javascript
{
  "version": "2025-11-02",
  "resources": {
    "targetGroup": {
      "type": "aws/elasticloadbalancingv2/targetGroup",
      "metadata": {
        "displayName": "Orders API targets"
      },
      "spec": {
        "targetType": "ip",
        "protocol": "HTTP",
        "protocolVersion": "HTTP1",
        "port": 8080,
        "vpcId": "vpc-0a1b2c3d4e5f60001",
        "healthCheckPath": "/health",
        "healthCheckIntervalSeconds": 15,
        "healthCheckTimeoutSeconds": 5,
        "healthyThresholdCount": 3,
        "unhealthyThresholdCount": 2,
        "matcher": {
          "httpCode": "200-299"
        },
        "targetGroupAttributes": [
          {
            "key": "deregistration_delay.timeout_seconds",
            "value": "30"
          }
        ],
        "targets": [
          {
            "id": "10.0.1.15",
            "port": 8080
          }
        ],
        "tags": [
          {
            "key": "service",
            "value": "orders"
          }
        ]
      }
    }
  }
}
```
