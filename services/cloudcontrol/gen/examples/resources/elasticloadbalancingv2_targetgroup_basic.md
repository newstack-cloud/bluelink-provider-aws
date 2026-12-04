A basic AWS ElasticLoadBalancingV2 TargetGroup with the minimum configuration.

```blueprintlang
version "2025-11-02"

resource targetGroup: aws/elasticloadbalancingv2/targetGroup {
    metadata {
        displayName = "AWS ElasticLoadBalancingV2 TargetGroup basic"
    }
    spec {
        healthCheckEnabled = false
    }
}
```

```yaml
version: "2025-11-02"
resources:
    targetGroup:
        type: aws/elasticloadbalancingv2/targetGroup
        metadata:
            displayName: AWS ElasticLoadBalancingV2 TargetGroup basic
        spec:
            healthCheckEnabled: false
```

```javascript
{
  "version": "2025-11-02",
  "resources": {
    "targetGroup": {
      "type": "aws/elasticloadbalancingv2/targetGroup",
      "metadata": {
        "displayName": "AWS ElasticLoadBalancingV2 TargetGroup basic"
      },
      "spec": {
        "healthCheckEnabled": false
      }
    }
  }
}
```
