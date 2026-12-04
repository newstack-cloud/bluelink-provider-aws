A basic AWS ECS Service with the minimum configuration.

```blueprintlang
version "2025-11-02"

resource service: aws/ecs/service {
    metadata {
        displayName = "AWS ECS Service basic"
    }
    spec {
        serviceName = "example-service-name"
    }
}
```

```yaml
version: "2025-11-02"
resources:
    service:
        type: aws/ecs/service
        metadata:
            displayName: AWS ECS Service basic
        spec:
            serviceName: example-service-name
```

```javascript
{
  "version": "2025-11-02",
  "resources": {
    "service": {
      "type": "aws/ecs/service",
      "metadata": {
        "displayName": "AWS ECS Service basic"
      },
      "spec": {
        "serviceName": "example-service-name"
      }
    }
  }
}
```
