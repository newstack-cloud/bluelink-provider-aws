A basic AWS ECS TaskDefinition with the minimum configuration.

```blueprintlang
version "2025-11-02"

resource taskDefinition: aws/ecs/taskDefinition {
    metadata {
        displayName = "AWS ECS TaskDefinition basic"
    }
    spec {
        cpu = "example-cpu"
    }
}
```

```yaml
version: "2025-11-02"
resources:
    taskDefinition:
        type: aws/ecs/taskDefinition
        metadata:
            displayName: AWS ECS TaskDefinition basic
        spec:
            cpu: example-cpu
```

```javascript
{
  "version": "2025-11-02",
  "resources": {
    "taskDefinition": {
      "type": "aws/ecs/taskDefinition",
      "metadata": {
        "displayName": "AWS ECS TaskDefinition basic"
      },
      "spec": {
        "cpu": "example-cpu"
      }
    }
  }
}
```
