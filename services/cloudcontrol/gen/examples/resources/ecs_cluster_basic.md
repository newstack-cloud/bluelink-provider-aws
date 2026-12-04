A basic AWS ECS Cluster with the minimum configuration.

```blueprintlang
version "2025-11-02"

resource cluster: aws/ecs/cluster {
    metadata {
        displayName = "AWS ECS Cluster basic"
    }
    spec {
        clusterName = "example-cluster-name"
    }
}
```

```yaml
version: "2025-11-02"
resources:
    cluster:
        type: aws/ecs/cluster
        metadata:
            displayName: AWS ECS Cluster basic
        spec:
            clusterName: example-cluster-name
```

```javascript
{
  "version": "2025-11-02",
  "resources": {
    "cluster": {
      "type": "aws/ecs/cluster",
      "metadata": {
        "displayName": "AWS ECS Cluster basic"
      },
      "spec": {
        "clusterName": "example-cluster-name"
      }
    }
  }
}
```
