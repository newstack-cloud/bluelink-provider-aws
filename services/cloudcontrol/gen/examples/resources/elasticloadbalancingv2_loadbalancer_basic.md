A basic AWS ElasticLoadBalancingV2 LoadBalancer with the minimum configuration.

```blueprintlang
version "2025-11-02"

resource loadBalancer: aws/elasticloadbalancingv2/loadBalancer {
    metadata {
        displayName = "AWS ElasticLoadBalancingV2 LoadBalancer basic"
    }
    spec {
        enableCapacityReservationProvisionStabilize = false
    }
}
```

```yaml
version: "2025-11-02"
resources:
    loadBalancer:
        type: aws/elasticloadbalancingv2/loadBalancer
        metadata:
            displayName: AWS ElasticLoadBalancingV2 LoadBalancer basic
        spec:
            enableCapacityReservationProvisionStabilize: false
```

```javascript
{
  "version": "2025-11-02",
  "resources": {
    "loadBalancer": {
      "type": "aws/elasticloadbalancingv2/loadBalancer",
      "metadata": {
        "displayName": "AWS ElasticLoadBalancingV2 LoadBalancer basic"
      },
      "spec": {
        "enableCapacityReservationProvisionStabilize": false
      }
    }
  }
}
```
