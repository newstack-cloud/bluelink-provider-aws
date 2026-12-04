A AWS ECR Repository configured with the full set of available properties.

```blueprintlang
version "2025-11-02"

resource repository: aws/ecr/repository {
    metadata {
        displayName = "AWS ECR Repository complete"
    }
    spec {
        emptyOnDelete = false
        encryptionConfiguration = {
            encryptionType = "AES256",
            kmsKey = "example-kms-key"
        }
        imageScanningConfiguration = {
            scanOnPush = false
        }
        imageTagMutability = "MUTABLE"
        imageTagMutabilityExclusionFilters = [
            {
                imageTagMutabilityExclusionFilterType = "WILDCARD",
                imageTagMutabilityExclusionFilterValue = "example-image-tag-mutability-exclusion-filter-value"
            }
        ]
        lifecyclePolicy = {
            lifecyclePolicyText = "example-lifecycle-policy-text",
            registryId = "example-registry-id"
        }
        repositoryName = "example-repository-name"
        repositoryPolicyText = {
            exampleKey = "example-value"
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
    repository:
        type: aws/ecr/repository
        metadata:
            displayName: AWS ECR Repository complete
        spec:
            emptyOnDelete: false
            encryptionConfiguration:
                encryptionType: AES256
                kmsKey: example-kms-key
            imageScanningConfiguration:
                scanOnPush: false
            imageTagMutability: MUTABLE
            imageTagMutabilityExclusionFilters:
                - imageTagMutabilityExclusionFilterType: WILDCARD
                  imageTagMutabilityExclusionFilterValue: example-image-tag-mutability-exclusion-filter-value
            lifecyclePolicy:
                lifecyclePolicyText: example-lifecycle-policy-text
                registryId: example-registry-id
            repositoryName: example-repository-name
            repositoryPolicyText:
                exampleKey: example-value
            tags:
                - key: example-key
                  value: example-value
```

```javascript
{
  "version": "2025-11-02",
  "resources": {
    "repository": {
      "type": "aws/ecr/repository",
      "metadata": {
        "displayName": "AWS ECR Repository complete"
      },
      "spec": {
        "emptyOnDelete": false,
        "encryptionConfiguration": {
          "encryptionType": "AES256",
          "kmsKey": "example-kms-key"
        },
        "imageScanningConfiguration": {
          "scanOnPush": false
        },
        "imageTagMutability": "MUTABLE",
        "imageTagMutabilityExclusionFilters": [
          {
            "imageTagMutabilityExclusionFilterType": "WILDCARD",
            "imageTagMutabilityExclusionFilterValue": "example-image-tag-mutability-exclusion-filter-value"
          }
        ],
        "lifecyclePolicy": {
          "lifecyclePolicyText": "example-lifecycle-policy-text",
          "registryId": "example-registry-id"
        },
        "repositoryName": "example-repository-name",
        "repositoryPolicyText": {
          "exampleKey": "example-value"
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
