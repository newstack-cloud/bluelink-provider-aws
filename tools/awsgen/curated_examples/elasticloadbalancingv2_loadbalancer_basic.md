A basic internet-facing AWS ElasticLoadBalancingV2 LoadBalancer of the application type, on two subnets with one security group.

```blueprintlang
version "2025-11-02"

resource loadBalancer: aws/elasticloadbalancingv2/loadBalancer {
    metadata {
        displayName = "Orders API load balancer"
    }
    spec {
        type = "application"
        scheme = "internet-facing"
        subnets = [
            "subnet-0a1b2c3d4e5f60001",
            "subnet-0a1b2c3d4e5f60002"
        ]
        securityGroups = [
            "sg-0a1b2c3d4e5f60001"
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
            displayName: Orders API load balancer
        spec:
            type: application
            scheme: internet-facing
            subnets:
                - subnet-0a1b2c3d4e5f60001
                - subnet-0a1b2c3d4e5f60002
            securityGroups:
                - sg-0a1b2c3d4e5f60001
```

```javascript
{
  "version": "2025-11-02",
  "resources": {
    "loadBalancer": {
      "type": "aws/elasticloadbalancingv2/loadBalancer",
      "metadata": {
        "displayName": "Orders API load balancer"
      },
      "spec": {
        "type": "application",
        "scheme": "internet-facing",
        "subnets": [
          "subnet-0a1b2c3d4e5f60001",
          "subnet-0a1b2c3d4e5f60002"
        ],
        "securityGroups": [
          "sg-0a1b2c3d4e5f60001"
        ]
      }
    }
  }
}
```
