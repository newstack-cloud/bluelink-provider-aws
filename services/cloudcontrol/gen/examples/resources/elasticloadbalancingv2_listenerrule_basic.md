A basic AWS ElasticLoadBalancingV2 ListenerRule that forwards requests whose path matches /api/* to one target group.

```blueprintlang
version "2025-11-02"

resource listenerRule: aws/elasticloadbalancingv2/listenerRule {
    metadata {
        displayName = "Orders API path rule"
    }
    spec {
        listenerArn = "arn:aws:elasticloadbalancing:us-east-1:123456789012:listener/app/orders-api/50dc6c495c0c9188/f2f7dc8efc522ab2"
        priority = 10
        conditions = [
            {
                field = "path-pattern",
                pathPatternConfig = {
                    values = [
                        "/api/*"
                    ]
                }
            }
        ]
        actions = [
            {
                type = "forward",
                targetGroupArn = "arn:aws:elasticloadbalancing:us-east-1:123456789012:targetgroup/orders-api/73e2d6bc24d8a067"
            }
        ]
    }
}
```

```yaml
version: "2025-11-02"
resources:
    listenerRule:
        type: aws/elasticloadbalancingv2/listenerRule
        metadata:
            displayName: Orders API path rule
        spec:
            listenerArn: arn:aws:elasticloadbalancing:us-east-1:123456789012:listener/app/orders-api/50dc6c495c0c9188/f2f7dc8efc522ab2
            priority: 10
            conditions:
                - field: path-pattern
                  pathPatternConfig:
                    values:
                        - /api/*
            actions:
                - type: forward
                  targetGroupArn: arn:aws:elasticloadbalancing:us-east-1:123456789012:targetgroup/orders-api/73e2d6bc24d8a067
```

```javascript
{
  "version": "2025-11-02",
  "resources": {
    "listenerRule": {
      "type": "aws/elasticloadbalancingv2/listenerRule",
      "metadata": {
        "displayName": "Orders API path rule"
      },
      "spec": {
        "listenerArn": "arn:aws:elasticloadbalancing:us-east-1:123456789012:listener/app/orders-api/50dc6c495c0c9188/f2f7dc8efc522ab2",
        "priority": 10,
        "conditions": [
          {
            "field": "path-pattern",
            "pathPatternConfig": {
              "values": [
                "/api/*"
              ]
            }
          }
        ],
        "actions": [
          {
            "type": "forward",
            "targetGroupArn": "arn:aws:elasticloadbalancing:us-east-1:123456789012:targetgroup/orders-api/73e2d6bc24d8a067"
          }
        ]
      }
    }
  }
}
```
