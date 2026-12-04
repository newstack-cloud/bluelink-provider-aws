A AWS ApplicationAutoScaling ScalableTarget configured with the full set of available properties.

```blueprintlang
version "2025-11-02"

resource scalableTarget: aws/applicationautoscaling/scalableTarget {
    metadata {
        displayName = "AWS ApplicationAutoScaling ScalableTarget complete"
    }
    spec {
        maxCapacity = 1
        minCapacity = 1
        resourceId = "example-resource-id"
        roleARN = "example-role-a-r-n"
        scalableDimension = "example-scalable-dimension"
        scheduledActions = [
            {
                endTime = "example-end-time",
                scalableTargetAction = {
                    maxCapacity = 1,
                    minCapacity = 1
                },
                schedule = "example-schedule",
                scheduledActionName = "example-scheduled-action-name",
                startTime = "example-start-time",
                timezone = "example-timezone"
            }
        ]
        serviceNamespace = "example-service-namespace"
        suspendedState = {
            dynamicScalingInSuspended = false,
            dynamicScalingOutSuspended = false,
            scheduledScalingSuspended = false
        }
        tags = [
            {
                key = "example-key",
                value = "example-value"
            }
        ]
    }
}
```

```yaml
version: "2025-11-02"
resources:
    scalableTarget:
        type: aws/applicationautoscaling/scalableTarget
        metadata:
            displayName: AWS ApplicationAutoScaling ScalableTarget complete
        spec:
            maxCapacity: 1
            minCapacity: 1
            resourceId: example-resource-id
            roleARN: example-role-a-r-n
            scalableDimension: example-scalable-dimension
            scheduledActions:
                - endTime: example-end-time
                  scalableTargetAction:
                    maxCapacity: 1
                    minCapacity: 1
                  schedule: example-schedule
                  scheduledActionName: example-scheduled-action-name
                  startTime: example-start-time
                  timezone: example-timezone
            serviceNamespace: example-service-namespace
            suspendedState:
                dynamicScalingInSuspended: false
                dynamicScalingOutSuspended: false
                scheduledScalingSuspended: false
            tags:
                - key: example-key
                  value: example-value
```

```javascript
{
  "version": "2025-11-02",
  "resources": {
    "scalableTarget": {
      "type": "aws/applicationautoscaling/scalableTarget",
      "metadata": {
        "displayName": "AWS ApplicationAutoScaling ScalableTarget complete"
      },
      "spec": {
        "maxCapacity": 1,
        "minCapacity": 1,
        "resourceId": "example-resource-id",
        "roleARN": "example-role-a-r-n",
        "scalableDimension": "example-scalable-dimension",
        "scheduledActions": [
          {
            "endTime": "example-end-time",
            "scalableTargetAction": {
              "maxCapacity": 1,
              "minCapacity": 1
            },
            "schedule": "example-schedule",
            "scheduledActionName": "example-scheduled-action-name",
            "startTime": "example-start-time",
            "timezone": "example-timezone"
          }
        ],
        "serviceNamespace": "example-service-namespace",
        "suspendedState": {
          "dynamicScalingInSuspended": false,
          "dynamicScalingOutSuspended": false,
          "scheduledScalingSuspended": false
        },
        "tags": [
          {
            "key": "example-key",
            "value": "example-value"
          }
        ]
      }
    }
  }
}
```
