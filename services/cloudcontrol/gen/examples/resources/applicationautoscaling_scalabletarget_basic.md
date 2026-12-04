A basic AWS ApplicationAutoScaling ScalableTarget with the minimum configuration.

```blueprintlang
version "2025-11-02"

resource scalableTarget: aws/applicationautoscaling/scalableTarget {
    metadata {
        displayName = "AWS ApplicationAutoScaling ScalableTarget basic"
    }
    spec {
        maxCapacity = 1
        minCapacity = 1
        resourceId = "example-resource-id"
        scalableDimension = "example-scalable-dimension"
        serviceNamespace = "example-service-namespace"
    }
}
```

```yaml
version: "2025-11-02"
resources:
    scalableTarget:
        type: aws/applicationautoscaling/scalableTarget
        metadata:
            displayName: AWS ApplicationAutoScaling ScalableTarget basic
        spec:
            maxCapacity: 1
            minCapacity: 1
            resourceId: example-resource-id
            scalableDimension: example-scalable-dimension
            serviceNamespace: example-service-namespace
```

```javascript
{
  "version": "2025-11-02",
  "resources": {
    "scalableTarget": {
      "type": "aws/applicationautoscaling/scalableTarget",
      "metadata": {
        "displayName": "AWS ApplicationAutoScaling ScalableTarget basic"
      },
      "spec": {
        "maxCapacity": 1,
        "minCapacity": 1,
        "resourceId": "example-resource-id",
        "scalableDimension": "example-scalable-dimension",
        "serviceNamespace": "example-service-namespace"
      }
    }
  }
}
```
