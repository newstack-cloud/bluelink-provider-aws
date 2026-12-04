A complete AWS ElasticLoadBalancingV2 Listener for HTTPS on port 443 with a certificate and TLS policy, a default action that splits traffic 90/10 across two target groups with stickiness, a listener attribute and tags.

```blueprintlang
version "2025-11-02"

resource listener: aws/elasticloadbalancingv2/listener {
    metadata {
        displayName = "Orders API HTTPS listener"
    }
    spec {
        loadBalancerArn = "arn:aws:elasticloadbalancing:us-east-1:123456789012:loadbalancer/app/orders-api/50dc6c495c0c9188"
        protocol = "HTTPS"
        port = 443
        certificates = [
            {
                certificateArn = "arn:aws:acm:us-east-1:123456789012:certificate/0a1b2c3d-4e5f-6a7b-8c9d-0e1f2a3b4c5d"
            }
        ]
        sslPolicy = "ELBSecurityPolicy-TLS13-1-2-2021-06"
        defaultActions = [
            {
                type = "forward",
                forwardConfig = {
                    targetGroups = [
                        {
                            targetGroupArn = "arn:aws:elasticloadbalancing:us-east-1:123456789012:targetgroup/orders-api-blue/73e2d6bc24d8a067",
                            weight = 90
                        },
                        {
                            targetGroupArn = "arn:aws:elasticloadbalancing:us-east-1:123456789012:targetgroup/orders-api-green/2453ed029918f21f",
                            weight = 10
                        }
                    ],
                    targetGroupStickinessConfig = {
                        enabled = true,
                        durationSeconds = 3600
                    }
                }
            }
        ]
        listenerAttributes = [
            {
                key = "routing.http.response.server.enabled",
                value = "false"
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
    listener:
        type: aws/elasticloadbalancingv2/listener
        metadata:
            displayName: Orders API HTTPS listener
        spec:
            loadBalancerArn: arn:aws:elasticloadbalancing:us-east-1:123456789012:loadbalancer/app/orders-api/50dc6c495c0c9188
            protocol: HTTPS
            port: 443
            certificates:
                - certificateArn: arn:aws:acm:us-east-1:123456789012:certificate/0a1b2c3d-4e5f-6a7b-8c9d-0e1f2a3b4c5d
            sslPolicy: ELBSecurityPolicy-TLS13-1-2-2021-06
            defaultActions:
                - type: forward
                  forwardConfig:
                    targetGroups:
                        - targetGroupArn: arn:aws:elasticloadbalancing:us-east-1:123456789012:targetgroup/orders-api-blue/73e2d6bc24d8a067
                          weight: 90
                        - targetGroupArn: arn:aws:elasticloadbalancing:us-east-1:123456789012:targetgroup/orders-api-green/2453ed029918f21f
                          weight: 10
                    targetGroupStickinessConfig:
                        enabled: true
                        durationSeconds: 3600
            listenerAttributes:
                - key: routing.http.response.server.enabled
                  value: "false"
            tags:
                - key: service
                  value: orders
```

```javascript
{
  "version": "2025-11-02",
  "resources": {
    "listener": {
      "type": "aws/elasticloadbalancingv2/listener",
      "metadata": {
        "displayName": "Orders API HTTPS listener"
      },
      "spec": {
        "loadBalancerArn": "arn:aws:elasticloadbalancing:us-east-1:123456789012:loadbalancer/app/orders-api/50dc6c495c0c9188",
        "protocol": "HTTPS",
        "port": 443,
        "certificates": [
          {
            "certificateArn": "arn:aws:acm:us-east-1:123456789012:certificate/0a1b2c3d-4e5f-6a7b-8c9d-0e1f2a3b4c5d"
          }
        ],
        "sslPolicy": "ELBSecurityPolicy-TLS13-1-2-2021-06",
        "defaultActions": [
          {
            "type": "forward",
            "forwardConfig": {
              "targetGroups": [
                {
                  "targetGroupArn": "arn:aws:elasticloadbalancing:us-east-1:123456789012:targetgroup/orders-api-blue/73e2d6bc24d8a067",
                  "weight": 90
                },
                {
                  "targetGroupArn": "arn:aws:elasticloadbalancing:us-east-1:123456789012:targetgroup/orders-api-green/2453ed029918f21f",
                  "weight": 10
                }
              ],
              "targetGroupStickinessConfig": {
                "enabled": true,
                "durationSeconds": 3600
              }
            }
          }
        ],
        "listenerAttributes": [
          {
            "key": "routing.http.response.server.enabled",
            "value": "false"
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
