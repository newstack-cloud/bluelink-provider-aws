A basic AWS ElasticLoadBalancingV2 Listener for HTTP on port 80, with a default action that forwards to one target group.

```blueprintlang
version "2025-11-02"

resource listener: aws/elasticloadbalancingv2/listener {
    metadata {
        displayName = "Orders API HTTP listener"
    }
    spec {
        loadBalancerArn = "arn:aws:elasticloadbalancing:us-east-1:123456789012:loadbalancer/app/orders-api/50dc6c495c0c9188"
        protocol = "HTTP"
        port = 80
        defaultActions = [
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
    listener:
        type: aws/elasticloadbalancingv2/listener
        metadata:
            displayName: Orders API HTTP listener
        spec:
            loadBalancerArn: arn:aws:elasticloadbalancing:us-east-1:123456789012:loadbalancer/app/orders-api/50dc6c495c0c9188
            protocol: HTTP
            port: 80
            defaultActions:
                - type: forward
                  targetGroupArn: arn:aws:elasticloadbalancing:us-east-1:123456789012:targetgroup/orders-api/73e2d6bc24d8a067
```

```javascript
{
  "version": "2025-11-02",
  "resources": {
    "listener": {
      "type": "aws/elasticloadbalancingv2/listener",
      "metadata": {
        "displayName": "Orders API HTTP listener"
      },
      "spec": {
        "loadBalancerArn": "arn:aws:elasticloadbalancing:us-east-1:123456789012:loadbalancer/app/orders-api/50dc6c495c0c9188",
        "protocol": "HTTP",
        "port": 80,
        "defaultActions": [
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
