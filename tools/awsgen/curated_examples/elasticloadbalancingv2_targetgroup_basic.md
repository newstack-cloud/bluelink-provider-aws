A basic AWS ElasticLoadBalancingV2 TargetGroup that routes HTTP traffic on port 8080 to IP targets in a VPC.

```blueprintlang
version "2025-11-02"

resource targetGroup: aws/elasticloadbalancingv2/targetGroup {
    metadata {
        displayName = "Orders API targets"
    }
    spec {
        targetType = "ip"
        protocol = "HTTP"
        port = 8080
        vpcId = "vpc-0a1b2c3d4e5f60001"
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
            port: 8080
            vpcId: vpc-0a1b2c3d4e5f60001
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
        "port": 8080,
        "vpcId": "vpc-0a1b2c3d4e5f60001"
      }
    }
  }
}
```
