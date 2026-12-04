A basic AWS ApplicationAutoScaling ScalingPolicy with the minimum configuration.

```blueprintlang
version "2025-11-02"

resource scalingPolicy: aws/applicationautoscaling/scalingPolicy {
    metadata {
        displayName = "AWS ApplicationAutoScaling ScalingPolicy basic"
    }
    spec {
        policyName = "example-policy-name"
        policyType = "example-policy-type"
    }
}
```

```yaml
version: "2025-11-02"
resources:
    scalingPolicy:
        type: aws/applicationautoscaling/scalingPolicy
        metadata:
            displayName: AWS ApplicationAutoScaling ScalingPolicy basic
        spec:
            policyName: example-policy-name
            policyType: example-policy-type
```

```javascript
{
  "version": "2025-11-02",
  "resources": {
    "scalingPolicy": {
      "type": "aws/applicationautoscaling/scalingPolicy",
      "metadata": {
        "displayName": "AWS ApplicationAutoScaling ScalingPolicy basic"
      },
      "spec": {
        "policyName": "example-policy-name",
        "policyType": "example-policy-type"
      }
    }
  }
}
```
