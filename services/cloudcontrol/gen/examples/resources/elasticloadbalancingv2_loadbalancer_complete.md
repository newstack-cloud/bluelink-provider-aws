A complete internal AWS ElasticLoadBalancingV2 LoadBalancer of the application type, with an explicit name, subnet mappings, an idle timeout, access logs and tags. The access log bucket must already allow Elastic Load Balancing to write to it.

```blueprintlang
version "2025-11-02"

resource loadBalancer: aws/elasticloadbalancingv2/loadBalancer {
    metadata {
        displayName = "Orders internal load balancer"
    }
    spec {
        name = "orders-internal-alb"
        type = "application"
        scheme = "internal"
        ipAddressType = "ipv4"
        subnetMappings = [
            {
                subnetId = "subnet-0a1b2c3d4e5f60003"
            },
            {
                subnetId = "subnet-0a1b2c3d4e5f60004"
            }
        ]
        securityGroups = [
            "sg-0a1b2c3d4e5f60002"
        ]
        loadBalancerAttributes = [
            {
                key = "idle_timeout.timeout_seconds",
                value = "120"
            },
            {
                key = "access_logs.s3.enabled",
                value = "true"
            },
            {
                key = "access_logs.s3.bucket",
                value = "orders-alb-access-logs"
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
    loadBalancer:
        type: aws/elasticloadbalancingv2/loadBalancer
        metadata:
            displayName: Orders internal load balancer
        spec:
            name: orders-internal-alb
            type: application
            scheme: internal
            ipAddressType: ipv4
            subnetMappings:
                - subnetId: subnet-0a1b2c3d4e5f60003
                - subnetId: subnet-0a1b2c3d4e5f60004
            securityGroups:
                - sg-0a1b2c3d4e5f60002
            loadBalancerAttributes:
                - key: idle_timeout.timeout_seconds
                  value: "120"
                - key: access_logs.s3.enabled
                  value: "true"
                - key: access_logs.s3.bucket
                  value: orders-alb-access-logs
            tags:
                - key: service
                  value: orders
```

```javascript
{
  "version": "2025-11-02",
  "resources": {
    "loadBalancer": {
      "type": "aws/elasticloadbalancingv2/loadBalancer",
      "metadata": {
        "displayName": "Orders internal load balancer"
      },
      "spec": {
        "name": "orders-internal-alb",
        "type": "application",
        "scheme": "internal",
        "ipAddressType": "ipv4",
        "subnetMappings": [
          {
            "subnetId": "subnet-0a1b2c3d4e5f60003"
          },
          {
            "subnetId": "subnet-0a1b2c3d4e5f60004"
          }
        ],
        "securityGroups": [
          "sg-0a1b2c3d4e5f60002"
        ],
        "loadBalancerAttributes": [
          {
            "key": "idle_timeout.timeout_seconds",
            "value": "120"
          },
          {
            "key": "access_logs.s3.enabled",
            "value": "true"
          },
          {
            "key": "access_logs.s3.bucket",
            "value": "orders-alb-access-logs"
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
