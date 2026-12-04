A basic AWS ECR Repository with the minimum configuration.

```blueprintlang
version "2025-11-02"

resource repository: aws/ecr/repository {
    metadata {
        displayName = "AWS ECR Repository basic"
    }
    spec {
        repositoryName = "example-repository-name"
    }
}
```

```yaml
version: "2025-11-02"
resources:
    repository:
        type: aws/ecr/repository
        metadata:
            displayName: AWS ECR Repository basic
        spec:
            repositoryName: example-repository-name
```

```javascript
{
  "version": "2025-11-02",
  "resources": {
    "repository": {
      "type": "aws/ecr/repository",
      "metadata": {
        "displayName": "AWS ECR Repository basic"
      },
      "spec": {
        "repositoryName": "example-repository-name"
      }
    }
  }
}
```
