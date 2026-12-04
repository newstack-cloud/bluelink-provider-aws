A AWS ECS Service configured with the full set of available properties.

```blueprintlang
version "2025-11-02"

resource service: aws/ecs/service {
    metadata {
        displayName = "AWS ECS Service complete"
    }
    spec {
        availabilityZoneRebalancing = "ENABLED"
        capacityProviderStrategy = [
            {
                base = 1,
                capacityProvider = "example-capacity-provider",
                weight = 1
            }
        ]
        cluster = "example-cluster"
        deploymentConfiguration = {
            alarms = {
                alarmNames = [
                    "example-alarm-name"
                ],
                enable = false,
                rollback = false
            },
            bakeTimeInMinutes = 0,
            canaryConfiguration = {
                canaryBakeTimeInMinutes = 0,
                canaryPercent = 0.1
            },
            deploymentCircuitBreaker = {
                enable = false,
                resetOnHealthyTask = false,
                rollback = false,
                thresholdConfiguration = {
                    type = "COUNT",
                    value = 1
                }
            },
            earlySuccessCriteria = {
                enable = false,
                healthyPercent = 0,
                sourceServiceRevisionCleanup = "BLOCKING"
            },
            lifecycleHooks = [
                {
                    hookDetails = {
                        exampleKey = "example-value"
                    },
                    hookTargetArn = "example-hook-target-arn",
                    lifecycleStages = [
                        "RECONCILE_SERVICE"
                    ],
                    roleArn = "example-role-arn",
                    targetType = "AWS_LAMBDA",
                    timeoutConfiguration = {
                        action = "ROLLBACK",
                        timeoutInMinutes = 1
                    }
                }
            ],
            linearConfiguration = {
                stepBakeTimeInMinutes = 0,
                stepPercent = 3
            },
            maximumPercent = 1,
            minimumHealthyPercent = 1,
            strategy = "ROLLING"
        }
        deploymentController = {
            type = "CODE_DEPLOY"
        }
        desiredCount = 1
        enableECSManagedTags = false
        enableExecuteCommand = false
        forceNewDeployment = {
            enableForceNewDeployment = false,
            forceNewDeploymentNonce = "example-force-new-deployment-nonce"
        }
        gatewayConnectors = [
            {
                deregistrationDelay = {
                    timeoutSeconds = 0
                },
                filters = {
                    accessTypes = [
                        "PUBLIC"
                    ]
                },
                healthCheck = {
                    healthCheckIntervalSeconds = 1,
                    healthCheckPath = "example-health-check-path",
                    healthCheckPort = 1,
                    healthCheckProtocol = "HTTP",
                    healthCheckTimeoutSeconds = 1,
                    healthyThresholdCount = 1,
                    matcher = {
                        grpcCode = "example-grpc-code",
                        httpCode = "example-http-code"
                    },
                    unhealthyThresholdCount = 1
                },
                portName = "example-port-name"
            }
        ]
        healthCheckGracePeriodSeconds = 1
        launchType = "EC2"
        loadBalancers = [
            {
                advancedConfiguration = {
                    alternateTargetGroupArn = "example-alternate-target-group-arn",
                    productionListenerRule = "example-production-listener-rule",
                    roleArn = "example-role-arn",
                    testListenerRule = "example-test-listener-rule"
                },
                containerName = "example-container-name",
                containerPort = 1,
                loadBalancerName = "example-load-balancer-name",
                targetGroupArn = "example-target-group-arn"
            }
        ]
        monitoring = {
            metricConfigurations = [
                {
                    metricNames = [
                        "CPUUtilization"
                    ],
                    resolutionSeconds = 1
                }
            ]
        }
        networkConfiguration = {
            awsvpcConfiguration = {
                assignPublicIp = "DISABLED",
                securityGroups = [
                    "example-security-group"
                ],
                subnets = [
                    "example-subnet"
                ]
            }
        }
        placementConstraints = [
            {
                expression = "example-expression",
                type = "distinctInstance"
            }
        ]
        placementStrategies = [
            {
                field = "example-field",
                type = "binpack"
            }
        ]
        platformVersion = "example-platform-version"
        propagateTags = "SERVICE"
        role = "example-role"
        schedulingStrategy = "DAEMON"
        serviceConnectConfiguration = {
            accessLogConfiguration = {
                format = "TEXT",
                includeQueryParameters = "DISABLED"
            },
            containerConfigurations = [
                {
                    logLevel = "debug"
                }
            ],
            enabled = false,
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
            namespace = "example-namespace",
            services = [
                {
                    clientAliases = [
                        {
                            dnsName = "example-dns-name",
                            port = 1,
                            testTrafficRules = {
                                header = {
                                    name = "example-name",
                                    value = {
                                        exact = "example-exact"
                                    }
                                }
                            }
                        }
                    ],
                    discoveryName = "example-discovery-name",
                    ingressPortOverride = 1,
                    portName = "example-port-name",
                    timeout = {
                        idleTimeoutSeconds = 1,
                        perRequestTimeoutSeconds = 1
                    },
                    tls = {
                        issuerCertificateAuthority = {
                            awsPcaAuthorityArn = "example-aws-pca-authority-arn"
                        },
                        kmsKey = "example-kms-key",
                        roleArn = "example-role-arn"
                    }
                }
            ]
        }
        serviceName = "example-service-name"
        serviceRegistries = [
            {
                containerName = "example-container-name",
                containerPort = 1,
                port = 1,
                registryArn = "example-registry-arn"
            }
        ]
        tags = [
            {
                key = "example-key",
                value = "example-value"
            }
        ]
        taskDefinition = "example-task-definition"
        volumeConfigurations = [
            {
                managedEBSVolume = {
                    encrypted = false,
                    filesystemType = "example-filesystem-type",
                    iops = 1,
                    kmsKeyId = "example-kms-key-id",
                    roleArn = "example-role-arn",
                    sizeInGiB = 1,
                    snapshotId = "example-snapshot-id",
                    tagSpecifications = [
                        {
                            propagateTags = "SERVICE",
                            resourceType = "example-resource-type",
                            tags = [
                                {
                                    key = "example-key",
                                    value = "example-value"
                                }
                            ]
                        }
                    ],
                    throughput = 1,
                    volumeInitializationRate = 1,
                    volumeType = "example-volume-type"
                },
                name = "example-name"
            }
        ]
        vpcLatticeConfigurations = [
            {
                advancedConfiguration = {
                    alternateTargetGroupArn = "example-alternate-target-group-arn",
                    productionListenerRule = "example-production-listener-rule",
                    testListenerRule = "example-test-listener-rule"
                },
                portName = "example-port-name",
                roleArn = "example-role-arn",
                targetGroupArn = "example-target-group-arn"
            }
        ]
    }
}
```

```yaml
version: "2025-11-02"
resources:
    service:
        type: aws/ecs/service
        metadata:
            displayName: AWS ECS Service complete
        spec:
            availabilityZoneRebalancing: ENABLED
            capacityProviderStrategy:
                - base: 1
                  capacityProvider: example-capacity-provider
                  weight: 1
            cluster: example-cluster
            deploymentConfiguration:
                alarms:
                    alarmNames:
                        - example-alarm-name
                    enable: false
                    rollback: false
                bakeTimeInMinutes: 0
                canaryConfiguration:
                    canaryBakeTimeInMinutes: 0
                    canaryPercent: 0.1
                deploymentCircuitBreaker:
                    enable: false
                    resetOnHealthyTask: false
                    rollback: false
                    thresholdConfiguration:
                        type: COUNT
                        value: 1
                earlySuccessCriteria:
                    enable: false
                    healthyPercent: 0
                    sourceServiceRevisionCleanup: BLOCKING
                lifecycleHooks:
                    - hookDetails:
                        exampleKey: example-value
                      hookTargetArn: example-hook-target-arn
                      lifecycleStages:
                        - RECONCILE_SERVICE
                      roleArn: example-role-arn
                      targetType: AWS_LAMBDA
                      timeoutConfiguration:
                        action: ROLLBACK
                        timeoutInMinutes: 1
                linearConfiguration:
                    stepBakeTimeInMinutes: 0
                    stepPercent: 3
                maximumPercent: 1
                minimumHealthyPercent: 1
                strategy: ROLLING
            deploymentController:
                type: CODE_DEPLOY
            desiredCount: 1
            enableECSManagedTags: false
            enableExecuteCommand: false
            forceNewDeployment:
                enableForceNewDeployment: false
                forceNewDeploymentNonce: example-force-new-deployment-nonce
            gatewayConnectors:
                - deregistrationDelay:
                    timeoutSeconds: 0
                  filters:
                    accessTypes:
                        - PUBLIC
                  healthCheck:
                    healthCheckIntervalSeconds: 1
                    healthCheckPath: example-health-check-path
                    healthCheckPort: 1
                    healthCheckProtocol: HTTP
                    healthCheckTimeoutSeconds: 1
                    healthyThresholdCount: 1
                    matcher:
                        grpcCode: example-grpc-code
                        httpCode: example-http-code
                    unhealthyThresholdCount: 1
                  portName: example-port-name
            healthCheckGracePeriodSeconds: 1
            launchType: EC2
            loadBalancers:
                - advancedConfiguration:
                    alternateTargetGroupArn: example-alternate-target-group-arn
                    productionListenerRule: example-production-listener-rule
                    roleArn: example-role-arn
                    testListenerRule: example-test-listener-rule
                  containerName: example-container-name
                  containerPort: 1
                  loadBalancerName: example-load-balancer-name
                  targetGroupArn: example-target-group-arn
            monitoring:
                metricConfigurations:
                    - metricNames:
                        - CPUUtilization
                      resolutionSeconds: 1
            networkConfiguration:
                awsvpcConfiguration:
                    assignPublicIp: DISABLED
                    securityGroups:
                        - example-security-group
                    subnets:
                        - example-subnet
            placementConstraints:
                - expression: example-expression
                  type: distinctInstance
            placementStrategies:
                - field: example-field
                  type: binpack
            platformVersion: example-platform-version
            propagateTags: SERVICE
            role: example-role
            schedulingStrategy: DAEMON
            serviceConnectConfiguration:
                accessLogConfiguration:
                    format: TEXT
                    includeQueryParameters: DISABLED
                containerConfigurations:
                    - logLevel: debug
                enabled: false
                logConfiguration:
                    logDriver: example-log-driver
                    options:
                        example: example-options
                    secretOptions:
                        - name: example-name
                          valueFrom: example-value-from
                namespace: example-namespace
                services:
                    - clientAliases:
                        - dnsName: example-dns-name
                          port: 1
                          testTrafficRules:
                            header:
                                name: example-name
                                value:
                                    exact: example-exact
                      discoveryName: example-discovery-name
                      ingressPortOverride: 1
                      portName: example-port-name
                      timeout:
                        idleTimeoutSeconds: 1
                        perRequestTimeoutSeconds: 1
                      tls:
                        issuerCertificateAuthority:
                            awsPcaAuthorityArn: example-aws-pca-authority-arn
                        kmsKey: example-kms-key
                        roleArn: example-role-arn
            serviceName: example-service-name
            serviceRegistries:
                - containerName: example-container-name
                  containerPort: 1
                  port: 1
                  registryArn: example-registry-arn
            tags:
                - key: example-key
                  value: example-value
            taskDefinition: example-task-definition
            volumeConfigurations:
                - managedEBSVolume:
                    encrypted: false
                    filesystemType: example-filesystem-type
                    iops: 1
                    kmsKeyId: example-kms-key-id
                    roleArn: example-role-arn
                    sizeInGiB: 1
                    snapshotId: example-snapshot-id
                    tagSpecifications:
                        - propagateTags: SERVICE
                          resourceType: example-resource-type
                          tags:
                            - key: example-key
                              value: example-value
                    throughput: 1
                    volumeInitializationRate: 1
                    volumeType: example-volume-type
                  name: example-name
            vpcLatticeConfigurations:
                - advancedConfiguration:
                    alternateTargetGroupArn: example-alternate-target-group-arn
                    productionListenerRule: example-production-listener-rule
                    testListenerRule: example-test-listener-rule
                  portName: example-port-name
                  roleArn: example-role-arn
                  targetGroupArn: example-target-group-arn
```

```javascript
{
  "version": "2025-11-02",
  "resources": {
    "service": {
      "type": "aws/ecs/service",
      "metadata": {
        "displayName": "AWS ECS Service complete"
      },
      "spec": {
        "availabilityZoneRebalancing": "ENABLED",
        "capacityProviderStrategy": [
          {
            "base": 1,
            "capacityProvider": "example-capacity-provider",
            "weight": 1
          }
        ],
        "cluster": "example-cluster",
        "deploymentConfiguration": {
          "alarms": {
            "alarmNames": [
              "example-alarm-name"
            ],
            "enable": false,
            "rollback": false
          },
          "bakeTimeInMinutes": 0,
          "canaryConfiguration": {
            "canaryBakeTimeInMinutes": 0,
            "canaryPercent": 0.1
          },
          "deploymentCircuitBreaker": {
            "enable": false,
            "resetOnHealthyTask": false,
            "rollback": false,
            "thresholdConfiguration": {
              "type": "COUNT",
              "value": 1
            }
          },
          "earlySuccessCriteria": {
            "enable": false,
            "healthyPercent": 0,
            "sourceServiceRevisionCleanup": "BLOCKING"
          },
          "lifecycleHooks": [
            {
              "hookDetails": {
                "exampleKey": "example-value"
              },
              "hookTargetArn": "example-hook-target-arn",
              "lifecycleStages": [
                "RECONCILE_SERVICE"
              ],
              "roleArn": "example-role-arn",
              "targetType": "AWS_LAMBDA",
              "timeoutConfiguration": {
                "action": "ROLLBACK",
                "timeoutInMinutes": 1
              }
            }
          ],
          "linearConfiguration": {
            "stepBakeTimeInMinutes": 0,
            "stepPercent": 3
          },
          "maximumPercent": 1,
          "minimumHealthyPercent": 1,
          "strategy": "ROLLING"
        },
        "deploymentController": {
          "type": "CODE_DEPLOY"
        },
        "desiredCount": 1,
        "enableECSManagedTags": false,
        "enableExecuteCommand": false,
        "forceNewDeployment": {
          "enableForceNewDeployment": false,
          "forceNewDeploymentNonce": "example-force-new-deployment-nonce"
        },
        "gatewayConnectors": [
          {
            "deregistrationDelay": {
              "timeoutSeconds": 0
            },
            "filters": {
              "accessTypes": [
                "PUBLIC"
              ]
            },
            "healthCheck": {
              "healthCheckIntervalSeconds": 1,
              "healthCheckPath": "example-health-check-path",
              "healthCheckPort": 1,
              "healthCheckProtocol": "HTTP",
              "healthCheckTimeoutSeconds": 1,
              "healthyThresholdCount": 1,
              "matcher": {
                "grpcCode": "example-grpc-code",
                "httpCode": "example-http-code"
              },
              "unhealthyThresholdCount": 1
            },
            "portName": "example-port-name"
          }
        ],
        "healthCheckGracePeriodSeconds": 1,
        "launchType": "EC2",
        "loadBalancers": [
          {
            "advancedConfiguration": {
              "alternateTargetGroupArn": "example-alternate-target-group-arn",
              "productionListenerRule": "example-production-listener-rule",
              "roleArn": "example-role-arn",
              "testListenerRule": "example-test-listener-rule"
            },
            "containerName": "example-container-name",
            "containerPort": 1,
            "loadBalancerName": "example-load-balancer-name",
            "targetGroupArn": "example-target-group-arn"
          }
        ],
        "monitoring": {
          "metricConfigurations": [
            {
              "metricNames": [
                "CPUUtilization"
              ],
              "resolutionSeconds": 1
            }
          ]
        },
        "networkConfiguration": {
          "awsvpcConfiguration": {
            "assignPublicIp": "DISABLED",
            "securityGroups": [
              "example-security-group"
            ],
            "subnets": [
              "example-subnet"
            ]
          }
        },
        "placementConstraints": [
          {
            "expression": "example-expression",
            "type": "distinctInstance"
          }
        ],
        "placementStrategies": [
          {
            "field": "example-field",
            "type": "binpack"
          }
        ],
        "platformVersion": "example-platform-version",
        "propagateTags": "SERVICE",
        "role": "example-role",
        "schedulingStrategy": "DAEMON",
        "serviceConnectConfiguration": {
          "accessLogConfiguration": {
            "format": "TEXT",
            "includeQueryParameters": "DISABLED"
          },
          "containerConfigurations": [
            {
              "logLevel": "debug"
            }
          ],
          "enabled": false,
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
          "namespace": "example-namespace",
          "services": [
            {
              "clientAliases": [
                {
                  "dnsName": "example-dns-name",
                  "port": 1,
                  "testTrafficRules": {
                    "header": {
                      "name": "example-name",
                      "value": {
                        "exact": "example-exact"
                      }
                    }
                  }
                }
              ],
              "discoveryName": "example-discovery-name",
              "ingressPortOverride": 1,
              "portName": "example-port-name",
              "timeout": {
                "idleTimeoutSeconds": 1,
                "perRequestTimeoutSeconds": 1
              },
              "tls": {
                "issuerCertificateAuthority": {
                  "awsPcaAuthorityArn": "example-aws-pca-authority-arn"
                },
                "kmsKey": "example-kms-key",
                "roleArn": "example-role-arn"
              }
            }
          ]
        },
        "serviceName": "example-service-name",
        "serviceRegistries": [
          {
            "containerName": "example-container-name",
            "containerPort": 1,
            "port": 1,
            "registryArn": "example-registry-arn"
          }
        ],
        "tags": [
          {
            "key": "example-key",
            "value": "example-value"
          }
        ],
        "taskDefinition": "example-task-definition",
        "volumeConfigurations": [
          {
            "managedEBSVolume": {
              "encrypted": false,
              "filesystemType": "example-filesystem-type",
              "iops": 1,
              "kmsKeyId": "example-kms-key-id",
              "roleArn": "example-role-arn",
              "sizeInGiB": 1,
              "snapshotId": "example-snapshot-id",
              "tagSpecifications": [
                {
                  "propagateTags": "SERVICE",
                  "resourceType": "example-resource-type",
                  "tags": [
                    {
                      "key": "example-key",
                      "value": "example-value"
                    }
                  ]
                }
              ],
              "throughput": 1,
              "volumeInitializationRate": 1,
              "volumeType": "example-volume-type"
            },
            "name": "example-name"
          }
        ],
        "vpcLatticeConfigurations": [
          {
            "advancedConfiguration": {
              "alternateTargetGroupArn": "example-alternate-target-group-arn",
              "productionListenerRule": "example-production-listener-rule",
              "testListenerRule": "example-test-listener-rule"
            },
            "portName": "example-port-name",
            "roleArn": "example-role-arn",
            "targetGroupArn": "example-target-group-arn"
          }
        ]
      }
    }
  }
}
```
