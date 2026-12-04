A AWS ECS TaskDefinition configured with the full set of available properties.

```blueprintlang
version "2025-11-02"

resource taskDefinition: aws/ecs/taskDefinition {
    metadata {
        displayName = "AWS ECS TaskDefinition complete"
    }
    spec {
        containerDefinitions = [
            {
                command = [
                    "example-command"
                ],
                cpu = 1,
                credentialSpecs = [
                    "example-credential-spec"
                ],
                dependsOn = [
                    {
                        condition = "example-condition",
                        containerName = "example-container-name"
                    }
                ],
                disableNetworking = false,
                dnsSearchDomains = [
                    "example-dns-search-domain"
                ],
                dnsServers = [
                    "example-dns-server"
                ],
                dockerLabels = {
                    example = "example-docker-labels"
                },
                dockerSecurityOptions = [
                    "example-docker-security-option"
                ],
                entryPoint = [
                    "example-entry-point"
                ],
                environment = [
                    {
                        name = "example-name",
                        value = "example-value"
                    }
                ],
                environmentFiles = [
                    {
                        type = "example-type",
                        value = "example-value"
                    }
                ],
                essential = false,
                extraHosts = [
                    {
                        hostname = "example-hostname",
                        ipAddress = "example-ip-address"
                    }
                ],
                firelensConfiguration = {
                    options = {
                        example = "example-options"
                    },
                    type = "example-type"
                },
                healthCheck = {
                    command = [
                        "example-command"
                    ],
                    interval = 1,
                    retries = 1,
                    startPeriod = 1,
                    timeout = 1
                },
                hostname = "example-hostname",
                image = "example-image",
                interactive = false,
                links = [
                    "example-link"
                ],
                linuxParameters = {
                    capabilities = {
                        add = [
                            "example-add"
                        ],
                        drop = [
                            "example-drop"
                        ]
                    },
                    devices = [
                        {
                            containerPath = "example-container-path",
                            hostPath = "example-host-path",
                            permissions = [
                                "example-permission"
                            ]
                        }
                    ],
                    initProcessEnabled = false,
                    maxSwap = 1,
                    sharedMemorySize = 1,
                    swappiness = 1,
                    tmpfs = [
                        {
                            containerPath = "example-container-path",
                            mountOptions = [
                                "example-mount-option"
                            ],
                            size = 1
                        }
                    ]
                },
                logConfiguration = {
                    logDriver = "example-log-driver",
                    options = {
                        example = "example-options"
                    },
                    secretOptions = [
                        {
                            name = "example-name",
                            valueFrom = "example-value-from"
                        }
                    ]
                },
                memory = 1,
                memoryReservation = 1,
                mountPoints = [
                    {
                        containerPath = "example-container-path",
                        readOnly = false,
                        sourceVolume = "example-source-volume"
                    }
                ],
                name = "example-name",
                portMappings = [
                    {
                        appProtocol = "http",
                        containerPort = 1,
                        containerPortRange = "example-container-port-range",
                        hostPort = 1,
                        name = "example-name",
                        protocol = "example-protocol"
                    }
                ],
                privileged = false,
                pseudoTerminal = false,
                readonlyRootFilesystem = false,
                repositoryCredentials = {
                    credentialsParameter = "example-credentials-parameter"
                },
                resourceRequirements = [
                    {
                        sharingStrategy = {
                            nvidiaMps = {
                                maxComputePercent = 1,
                                memory = 1
                            }
                        },
                        type = "example-type",
                        value = "example-value"
                    }
                ],
                restartPolicy = {
                    enabled = false,
                    ignoredExitCodes = [
                        1
                    ],
                    restartAttemptPeriod = 1
                },
                secrets = [
                    {
                        name = "example-name",
                        valueFrom = "example-value-from"
                    }
                ],
                startTimeout = 1,
                stopTimeout = 1,
                systemControls = [
                    {
                        namespace = "example-namespace",
                        value = "example-value"
                    }
                ],
                ulimits = [
                    {
                        hardLimit = 1,
                        name = "example-name",
                        softLimit = 1
                    }
                ],
                user = "example-user",
                versionConsistency = "enabled",
                volumesFrom = [
                    {
                        readOnly = false,
                        sourceContainer = "example-source-container"
                    }
                ],
                workingDirectory = "example-working-directory"
            }
        ]
        cpu = "example-cpu"
        enableFaultInjection = false
        ephemeralStorage = {
            sizeInGiB = 1
        }
        executionRoleArn = "example-execution-role-arn"
        family = "example-family"
        inferenceAccelerators = [
            {
                deviceName = "example-device-name",
                deviceType = "example-device-type"
            }
        ]
        ipcMode = "example-ipc-mode"
        memory = "example-memory"
        networkMode = "example-network-mode"
        pidMode = "example-pid-mode"
        placementConstraints = [
            {
                expression = "example-expression",
                type = "example-type"
            }
        ]
        proxyConfiguration = {
            containerName = "example-container-name",
            proxyConfigurationProperties = [
                {
                    name = "example-name",
                    value = "example-value"
                }
            ],
            type = "example-type"
        }
        requiresCompatibilities = [
            "example-requires-compatibility"
        ]
        runtimePlatform = {
            cpuArchitecture = "example-cpu-architecture",
            operatingSystemFamily = "example-operating-system-family"
        }
        tags = [
            {
                key = "example-key",
                value = "example-value"
            }
        ]
        taskRoleArn = "example-task-role-arn"
        trustedExecutionConfiguration = {
            attestationPolicy = "example-attestation-policy",
            isolationMode = "SHARED"
        }
        volumes = [
            {
                configuredAtLaunch = false,
                dockerVolumeConfiguration = {
                    autoprovision = false,
                    driver = "example-driver",
                    driverOpts = {
                        example = "example-driver-opts"
                    },
                    labels = {
                        example = "example-labels"
                    },
                    scope = "example-scope"
                },
                efsVolumeConfiguration = {
                    authorizationConfig = {
                        accessPointId = "example-access-point-id",
                        iam = "ENABLED"
                    },
                    filesystemId = "example-filesystem-id",
                    rootDirectory = "example-root-directory",
                    transitEncryption = "ENABLED",
                    transitEncryptionPort = 1
                },
                fSxWindowsFileServerVolumeConfiguration = {
                    authorizationConfig = {
                        credentialsParameter = "example-credentials-parameter",
                        domain = "example-domain"
                    },
                    fileSystemId = "example-file-system-id",
                    rootDirectory = "example-root-directory"
                },
                host = {
                    sourcePath = "example-source-path"
                },
                name = "example-name",
                s3FilesVolumeConfiguration = {
                    accessPointArn = "example-access-point-arn",
                    fileSystemArn = "example-file-system-arn",
                    rootDirectory = "example-root-directory",
                    transitEncryptionPort = 1
                }
            }
        ]
    }
}
```

```yaml
version: "2025-11-02"
resources:
    taskDefinition:
        type: aws/ecs/taskDefinition
        metadata:
            displayName: AWS ECS TaskDefinition complete
        spec:
            containerDefinitions:
                - command:
                    - example-command
                  cpu: 1
                  credentialSpecs:
                    - example-credential-spec
                  dependsOn:
                    - condition: example-condition
                      containerName: example-container-name
                  disableNetworking: false
                  dnsSearchDomains:
                    - example-dns-search-domain
                  dnsServers:
                    - example-dns-server
                  dockerLabels:
                    example: example-docker-labels
                  dockerSecurityOptions:
                    - example-docker-security-option
                  entryPoint:
                    - example-entry-point
                  environment:
                    - name: example-name
                      value: example-value
                  environmentFiles:
                    - type: example-type
                      value: example-value
                  essential: false
                  extraHosts:
                    - hostname: example-hostname
                      ipAddress: example-ip-address
                  firelensConfiguration:
                    options:
                        example: example-options
                    type: example-type
                  healthCheck:
                    command:
                        - example-command
                    interval: 1
                    retries: 1
                    startPeriod: 1
                    timeout: 1
                  hostname: example-hostname
                  image: example-image
                  interactive: false
                  links:
                    - example-link
                  linuxParameters:
                    capabilities:
                        add:
                            - example-add
                        drop:
                            - example-drop
                    devices:
                        - containerPath: example-container-path
                          hostPath: example-host-path
                          permissions:
                            - example-permission
                    initProcessEnabled: false
                    maxSwap: 1
                    sharedMemorySize: 1
                    swappiness: 1
                    tmpfs:
                        - containerPath: example-container-path
                          mountOptions:
                            - example-mount-option
                          size: 1
                  logConfiguration:
                    logDriver: example-log-driver
                    options:
                        example: example-options
                    secretOptions:
                        - name: example-name
                          valueFrom: example-value-from
                  memory: 1
                  memoryReservation: 1
                  mountPoints:
                    - containerPath: example-container-path
                      readOnly: false
                      sourceVolume: example-source-volume
                  name: example-name
                  portMappings:
                    - appProtocol: http
                      containerPort: 1
                      containerPortRange: example-container-port-range
                      hostPort: 1
                      name: example-name
                      protocol: example-protocol
                  privileged: false
                  pseudoTerminal: false
                  readonlyRootFilesystem: false
                  repositoryCredentials:
                    credentialsParameter: example-credentials-parameter
                  resourceRequirements:
                    - sharingStrategy:
                        nvidiaMps:
                            maxComputePercent: 1
                            memory: 1
                      type: example-type
                      value: example-value
                  restartPolicy:
                    enabled: false
                    ignoredExitCodes:
                        - 1
                    restartAttemptPeriod: 1
                  secrets:
                    - name: example-name
                      valueFrom: example-value-from
                  startTimeout: 1
                  stopTimeout: 1
                  systemControls:
                    - namespace: example-namespace
                      value: example-value
                  ulimits:
                    - hardLimit: 1
                      name: example-name
                      softLimit: 1
                  user: example-user
                  versionConsistency: enabled
                  volumesFrom:
                    - readOnly: false
                      sourceContainer: example-source-container
                  workingDirectory: example-working-directory
            cpu: example-cpu
            enableFaultInjection: false
            ephemeralStorage:
                sizeInGiB: 1
            executionRoleArn: example-execution-role-arn
            family: example-family
            inferenceAccelerators:
                - deviceName: example-device-name
                  deviceType: example-device-type
            ipcMode: example-ipc-mode
            memory: example-memory
            networkMode: example-network-mode
            pidMode: example-pid-mode
            placementConstraints:
                - expression: example-expression
                  type: example-type
            proxyConfiguration:
                containerName: example-container-name
                proxyConfigurationProperties:
                    - name: example-name
                      value: example-value
                type: example-type
            requiresCompatibilities:
                - example-requires-compatibility
            runtimePlatform:
                cpuArchitecture: example-cpu-architecture
                operatingSystemFamily: example-operating-system-family
            tags:
                - key: example-key
                  value: example-value
            taskRoleArn: example-task-role-arn
            trustedExecutionConfiguration:
                attestationPolicy: example-attestation-policy
                isolationMode: SHARED
            volumes:
                - configuredAtLaunch: false
                  dockerVolumeConfiguration:
                    autoprovision: false
                    driver: example-driver
                    driverOpts:
                        example: example-driver-opts
                    labels:
                        example: example-labels
                    scope: example-scope
                  efsVolumeConfiguration:
                    authorizationConfig:
                        accessPointId: example-access-point-id
                        iam: ENABLED
                    filesystemId: example-filesystem-id
                    rootDirectory: example-root-directory
                    transitEncryption: ENABLED
                    transitEncryptionPort: 1
                  fSxWindowsFileServerVolumeConfiguration:
                    authorizationConfig:
                        credentialsParameter: example-credentials-parameter
                        domain: example-domain
                    fileSystemId: example-file-system-id
                    rootDirectory: example-root-directory
                  host:
                    sourcePath: example-source-path
                  name: example-name
                  s3FilesVolumeConfiguration:
                    accessPointArn: example-access-point-arn
                    fileSystemArn: example-file-system-arn
                    rootDirectory: example-root-directory
                    transitEncryptionPort: 1
```

```javascript
{
  "version": "2025-11-02",
  "resources": {
    "taskDefinition": {
      "type": "aws/ecs/taskDefinition",
      "metadata": {
        "displayName": "AWS ECS TaskDefinition complete"
      },
      "spec": {
        "containerDefinitions": [
          {
            "command": [
              "example-command"
            ],
            "cpu": 1,
            "credentialSpecs": [
              "example-credential-spec"
            ],
            "dependsOn": [
              {
                "condition": "example-condition",
                "containerName": "example-container-name"
              }
            ],
            "disableNetworking": false,
            "dnsSearchDomains": [
              "example-dns-search-domain"
            ],
            "dnsServers": [
              "example-dns-server"
            ],
            "dockerLabels": {
              "example": "example-docker-labels"
            },
            "dockerSecurityOptions": [
              "example-docker-security-option"
            ],
            "entryPoint": [
              "example-entry-point"
            ],
            "environment": [
              {
                "name": "example-name",
                "value": "example-value"
              }
            ],
            "environmentFiles": [
              {
                "type": "example-type",
                "value": "example-value"
              }
            ],
            "essential": false,
            "extraHosts": [
              {
                "hostname": "example-hostname",
                "ipAddress": "example-ip-address"
              }
            ],
            "firelensConfiguration": {
              "options": {
                "example": "example-options"
              },
              "type": "example-type"
            },
            "healthCheck": {
              "command": [
                "example-command"
              ],
              "interval": 1,
              "retries": 1,
              "startPeriod": 1,
              "timeout": 1
            },
            "hostname": "example-hostname",
            "image": "example-image",
            "interactive": false,
            "links": [
              "example-link"
            ],
            "linuxParameters": {
              "capabilities": {
                "add": [
                  "example-add"
                ],
                "drop": [
                  "example-drop"
                ]
              },
              "devices": [
                {
                  "containerPath": "example-container-path",
                  "hostPath": "example-host-path",
                  "permissions": [
                    "example-permission"
                  ]
                }
              ],
              "initProcessEnabled": false,
              "maxSwap": 1,
              "sharedMemorySize": 1,
              "swappiness": 1,
              "tmpfs": [
                {
                  "containerPath": "example-container-path",
                  "mountOptions": [
                    "example-mount-option"
                  ],
                  "size": 1
                }
              ]
            },
            "logConfiguration": {
              "logDriver": "example-log-driver",
              "options": {
                "example": "example-options"
              },
              "secretOptions": [
                {
                  "name": "example-name",
                  "valueFrom": "example-value-from"
                }
              ]
            },
            "memory": 1,
            "memoryReservation": 1,
            "mountPoints": [
              {
                "containerPath": "example-container-path",
                "readOnly": false,
                "sourceVolume": "example-source-volume"
              }
            ],
            "name": "example-name",
            "portMappings": [
              {
                "appProtocol": "http",
                "containerPort": 1,
                "containerPortRange": "example-container-port-range",
                "hostPort": 1,
                "name": "example-name",
                "protocol": "example-protocol"
              }
            ],
            "privileged": false,
            "pseudoTerminal": false,
            "readonlyRootFilesystem": false,
            "repositoryCredentials": {
              "credentialsParameter": "example-credentials-parameter"
            },
            "resourceRequirements": [
              {
                "sharingStrategy": {
                  "nvidiaMps": {
                    "maxComputePercent": 1,
                    "memory": 1
                  }
                },
                "type": "example-type",
                "value": "example-value"
              }
            ],
            "restartPolicy": {
              "enabled": false,
              "ignoredExitCodes": [
                1
              ],
              "restartAttemptPeriod": 1
            },
            "secrets": [
              {
                "name": "example-name",
                "valueFrom": "example-value-from"
              }
            ],
            "startTimeout": 1,
            "stopTimeout": 1,
            "systemControls": [
              {
                "namespace": "example-namespace",
                "value": "example-value"
              }
            ],
            "ulimits": [
              {
                "hardLimit": 1,
                "name": "example-name",
                "softLimit": 1
              }
            ],
            "user": "example-user",
            "versionConsistency": "enabled",
            "volumesFrom": [
              {
                "readOnly": false,
                "sourceContainer": "example-source-container"
              }
            ],
            "workingDirectory": "example-working-directory"
          }
        ],
        "cpu": "example-cpu",
        "enableFaultInjection": false,
        "ephemeralStorage": {
          "sizeInGiB": 1
        },
        "executionRoleArn": "example-execution-role-arn",
        "family": "example-family",
        "inferenceAccelerators": [
          {
            "deviceName": "example-device-name",
            "deviceType": "example-device-type"
          }
        ],
        "ipcMode": "example-ipc-mode",
        "memory": "example-memory",
        "networkMode": "example-network-mode",
        "pidMode": "example-pid-mode",
        "placementConstraints": [
          {
            "expression": "example-expression",
            "type": "example-type"
          }
        ],
        "proxyConfiguration": {
          "containerName": "example-container-name",
          "proxyConfigurationProperties": [
            {
              "name": "example-name",
              "value": "example-value"
            }
          ],
          "type": "example-type"
        },
        "requiresCompatibilities": [
          "example-requires-compatibility"
        ],
        "runtimePlatform": {
          "cpuArchitecture": "example-cpu-architecture",
          "operatingSystemFamily": "example-operating-system-family"
        },
        "tags": [
          {
            "key": "example-key",
            "value": "example-value"
          }
        ],
        "taskRoleArn": "example-task-role-arn",
        "trustedExecutionConfiguration": {
          "attestationPolicy": "example-attestation-policy",
          "isolationMode": "SHARED"
        },
        "volumes": [
          {
            "configuredAtLaunch": false,
            "dockerVolumeConfiguration": {
              "autoprovision": false,
              "driver": "example-driver",
              "driverOpts": {
                "example": "example-driver-opts"
              },
              "labels": {
                "example": "example-labels"
              },
              "scope": "example-scope"
            },
            "efsVolumeConfiguration": {
              "authorizationConfig": {
                "accessPointId": "example-access-point-id",
                "iam": "ENABLED"
              },
              "filesystemId": "example-filesystem-id",
              "rootDirectory": "example-root-directory",
              "transitEncryption": "ENABLED",
              "transitEncryptionPort": 1
            },
            "fSxWindowsFileServerVolumeConfiguration": {
              "authorizationConfig": {
                "credentialsParameter": "example-credentials-parameter",
                "domain": "example-domain"
              },
              "fileSystemId": "example-file-system-id",
              "rootDirectory": "example-root-directory"
            },
            "host": {
              "sourcePath": "example-source-path"
            },
            "name": "example-name",
            "s3FilesVolumeConfiguration": {
              "accessPointArn": "example-access-point-arn",
              "fileSystemArn": "example-file-system-arn",
              "rootDirectory": "example-root-directory",
              "transitEncryptionPort": 1
            }
          }
        ]
      }
    }
  }
}
```
