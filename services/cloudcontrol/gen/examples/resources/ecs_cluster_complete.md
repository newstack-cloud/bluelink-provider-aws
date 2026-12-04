A AWS ECS Cluster configured with the full set of available properties.

```blueprintlang
version "2025-11-02"

resource cluster: aws/ecs/cluster {
    metadata {
        displayName = "AWS ECS Cluster complete"
    }
    spec {
        capacityProviders = [
            "example-capacity-provider"
        ]
        clusterName = "example-cluster-name"
        clusterSettings = [
            {
                name = "example-name",
                value = "example-value"
            }
        ]
        configuration = {
            executeCommandConfiguration = {
                kmsKeyId = "example-kms-key-id",
                logConfiguration = {
                    cloudWatchEncryptionEnabled = false,
                    cloudWatchLogGroupName = "example-cloud-watch-log-group-name",
                    s3BucketName = "example-s3-bucket-name",
                    s3EncryptionEnabled = false,
                    s3KeyPrefix = "example-s3-key-prefix"
                },
                logging = "example-logging"
            },
            managedStorageConfiguration = {
                fargateEphemeralStorageKmsKeyId = "example-fargate-ephemeral-storage-kms-key-id",
                kmsKeyId = "example-kms-key-id"
            }
        }
        defaultCapacityProviderStrategy = [
            {
                base = 1,
                capacityProvider = "example-capacity-provider",
                weight = 1
            }
        ]
        serviceConnectDefaults = {
            namespace = "example-namespace"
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
    cluster:
        type: aws/ecs/cluster
        metadata:
            displayName: AWS ECS Cluster complete
        spec:
            capacityProviders:
                - example-capacity-provider
            clusterName: example-cluster-name
            clusterSettings:
                - name: example-name
                  value: example-value
            configuration:
                executeCommandConfiguration:
                    kmsKeyId: example-kms-key-id
                    logConfiguration:
                        cloudWatchEncryptionEnabled: false
                        cloudWatchLogGroupName: example-cloud-watch-log-group-name
                        s3BucketName: example-s3-bucket-name
                        s3EncryptionEnabled: false
                        s3KeyPrefix: example-s3-key-prefix
                    logging: example-logging
                managedStorageConfiguration:
                    fargateEphemeralStorageKmsKeyId: example-fargate-ephemeral-storage-kms-key-id
                    kmsKeyId: example-kms-key-id
            defaultCapacityProviderStrategy:
                - base: 1
                  capacityProvider: example-capacity-provider
                  weight: 1
            serviceConnectDefaults:
                namespace: example-namespace
            tags:
                - key: example-key
                  value: example-value
```

```javascript
{
  "version": "2025-11-02",
  "resources": {
    "cluster": {
      "type": "aws/ecs/cluster",
      "metadata": {
        "displayName": "AWS ECS Cluster complete"
      },
      "spec": {
        "capacityProviders": [
          "example-capacity-provider"
        ],
        "clusterName": "example-cluster-name",
        "clusterSettings": [
          {
            "name": "example-name",
            "value": "example-value"
          }
        ],
        "configuration": {
          "executeCommandConfiguration": {
            "kmsKeyId": "example-kms-key-id",
            "logConfiguration": {
              "cloudWatchEncryptionEnabled": false,
              "cloudWatchLogGroupName": "example-cloud-watch-log-group-name",
              "s3BucketName": "example-s3-bucket-name",
              "s3EncryptionEnabled": false,
              "s3KeyPrefix": "example-s3-key-prefix"
            },
            "logging": "example-logging"
          },
          "managedStorageConfiguration": {
            "fargateEphemeralStorageKmsKeyId": "example-fargate-ephemeral-storage-kms-key-id",
            "kmsKeyId": "example-kms-key-id"
          }
        },
        "defaultCapacityProviderStrategy": [
          {
            "base": 1,
            "capacityProvider": "example-capacity-provider",
            "weight": 1
          }
        ],
        "serviceConnectDefaults": {
          "namespace": "example-namespace"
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
