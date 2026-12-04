A complete AWS ECS Service on Fargate behind a load balancer target group, using the rolling deployment controller with the deployment circuit breaker and rollback on, so a deployment whose tasks never become healthy fails, and an update rolls back, instead of hanging. The service references a cluster and a task definition from the same blueprint, and sets deployment limits, a health check grace period, tag propagation and tags. The target group and the CloudWatch log group must already exist.

```blueprintlang
version "2025-11-02"

resource cluster: aws/ecs/cluster {
    metadata {
        displayName = "Orders cluster"
    }
    spec {
        clusterName = "orders"
    }
}

resource taskDefinition: aws/ecs/taskDefinition {
    metadata {
        displayName = "Orders API task definition"
    }
    spec {
        family = "orders-api"
        requiresCompatibilities = ["FARGATE"]
        networkMode = "awsvpc"
        cpu = "512"
        memory = "1024"
        executionRoleArn = "arn:aws:iam::123456789012:role/orders-api-execution-role"
        taskRoleArn = "arn:aws:iam::123456789012:role/orders-api-task-role"
        containerDefinitions = [
            {
                name = "orders-api",
                image = "123456789012.dkr.ecr.us-east-1.amazonaws.com/orders-api:1.0.0",
                essential = true,
                portMappings = [
                    {
                        containerPort = 8080,
                        protocol = "tcp"
                    }
                ],
                environment = [
                    {
                        name = "LOG_LEVEL",
                        value = "info"
                    }
                ],
                logConfiguration = {
                    logDriver = "awslogs",
                    options = {
                        "awslogs-group" = "/ecs/orders-api",
                        "awslogs-region" = "us-east-1",
                        "awslogs-stream-prefix" = "orders-api"
                    }
                }
            }
        ]
    }
}

resource service: aws/ecs/service {
    metadata {
        displayName = "Orders API service"
    }
    spec {
        serviceName = "orders-api"
        cluster = cluster.spec.arn
        taskDefinition = taskDefinition.spec.taskDefinitionArn
        launchType = "FARGATE"
        platformVersion = "LATEST"
        desiredCount = 2
        availabilityZoneRebalancing = "ENABLED"
        deploymentController = {
            type = "ECS"
        }
        deploymentConfiguration = {
            maximumPercent = 200,
            minimumHealthyPercent = 100,
            deploymentCircuitBreaker = {
                enable = true,
                rollback = true
            }
        }
        networkConfiguration = {
            awsvpcConfiguration = {
                subnets = [
                    "subnet-0123456789abcdef0",
                    "subnet-0fedcba9876543210"
                ],
                securityGroups = [
                    "sg-0123456789abcdef0"
                ],
                assignPublicIp = "DISABLED"
            }
        }
        loadBalancers = [
            {
                targetGroupArn = "arn:aws:elasticloadbalancing:us-east-1:123456789012:targetgroup/orders-api/0123456789abcdef",
                containerName = "orders-api",
                containerPort = 8080
            }
        ]
        healthCheckGracePeriodSeconds = 60
        enableECSManagedTags = true
        propagateTags = "SERVICE"
        tags = [
            {
                key = "team",
                value = "orders"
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
            displayName: Orders cluster
        spec:
            clusterName: orders
    taskDefinition:
        type: aws/ecs/taskDefinition
        metadata:
            displayName: Orders API task definition
        spec:
            family: orders-api
            requiresCompatibilities:
                - FARGATE
            networkMode: awsvpc
            cpu: "512"
            memory: "1024"
            executionRoleArn: arn:aws:iam::123456789012:role/orders-api-execution-role
            taskRoleArn: arn:aws:iam::123456789012:role/orders-api-task-role
            containerDefinitions:
                - name: orders-api
                  image: 123456789012.dkr.ecr.us-east-1.amazonaws.com/orders-api:1.0.0
                  essential: true
                  portMappings:
                      - containerPort: 8080
                        protocol: tcp
                  environment:
                      - name: LOG_LEVEL
                        value: info
                  logConfiguration:
                      logDriver: awslogs
                      options:
                          awslogs-group: /ecs/orders-api
                          awslogs-region: us-east-1
                          awslogs-stream-prefix: orders-api
    service:
        type: aws/ecs/service
        metadata:
            displayName: Orders API service
        spec:
            serviceName: orders-api
            cluster: "${cluster.spec.arn}"
            taskDefinition: "${taskDefinition.spec.taskDefinitionArn}"
            launchType: FARGATE
            platformVersion: LATEST
            desiredCount: 2
            availabilityZoneRebalancing: ENABLED
            deploymentController:
                type: ECS
            deploymentConfiguration:
                maximumPercent: 200
                minimumHealthyPercent: 100
                deploymentCircuitBreaker:
                    enable: true
                    rollback: true
            networkConfiguration:
                awsvpcConfiguration:
                    subnets:
                        - subnet-0123456789abcdef0
                        - subnet-0fedcba9876543210
                    securityGroups:
                        - sg-0123456789abcdef0
                    assignPublicIp: DISABLED
            loadBalancers:
                - targetGroupArn: arn:aws:elasticloadbalancing:us-east-1:123456789012:targetgroup/orders-api/0123456789abcdef
                  containerName: orders-api
                  containerPort: 8080
            healthCheckGracePeriodSeconds: 60
            enableECSManagedTags: true
            propagateTags: SERVICE
            tags:
                - key: team
                  value: orders
```

```javascript
{
  "version": "2025-11-02",
  "resources": {
    "cluster": {
      "type": "aws/ecs/cluster",
      "metadata": {
        "displayName": "Orders cluster"
      },
      "spec": {
        "clusterName": "orders"
      }
    },
    "taskDefinition": {
      "type": "aws/ecs/taskDefinition",
      "metadata": {
        "displayName": "Orders API task definition"
      },
      "spec": {
        "family": "orders-api",
        "requiresCompatibilities": ["FARGATE"],
        "networkMode": "awsvpc",
        "cpu": "512",
        "memory": "1024",
        "executionRoleArn": "arn:aws:iam::123456789012:role/orders-api-execution-role",
        "taskRoleArn": "arn:aws:iam::123456789012:role/orders-api-task-role",
        "containerDefinitions": [
          {
            "name": "orders-api",
            "image": "123456789012.dkr.ecr.us-east-1.amazonaws.com/orders-api:1.0.0",
            "essential": true,
            "portMappings": [
              {
                "containerPort": 8080,
                "protocol": "tcp"
              }
            ],
            "environment": [
              {
                "name": "LOG_LEVEL",
                "value": "info"
              }
            ],
            "logConfiguration": {
              "logDriver": "awslogs",
              "options": {
                "awslogs-group": "/ecs/orders-api",
                "awslogs-region": "us-east-1",
                "awslogs-stream-prefix": "orders-api"
              }
            }
          }
        ]
      }
    },
    "service": {
      "type": "aws/ecs/service",
      "metadata": {
        "displayName": "Orders API service"
      },
      "spec": {
        "serviceName": "orders-api",
        "cluster": "${cluster.spec.arn}",
        "taskDefinition": "${taskDefinition.spec.taskDefinitionArn}",
        "launchType": "FARGATE",
        "platformVersion": "LATEST",
        "desiredCount": 2,
        "availabilityZoneRebalancing": "ENABLED",
        "deploymentController": {
          "type": "ECS"
        },
        "deploymentConfiguration": {
          "maximumPercent": 200,
          "minimumHealthyPercent": 100,
          "deploymentCircuitBreaker": {
            "enable": true,
            "rollback": true
          }
        },
        "networkConfiguration": {
          "awsvpcConfiguration": {
            "subnets": [
              "subnet-0123456789abcdef0",
              "subnet-0fedcba9876543210"
            ],
            "securityGroups": [
              "sg-0123456789abcdef0"
            ],
            "assignPublicIp": "DISABLED"
          }
        },
        "loadBalancers": [
          {
            "targetGroupArn": "arn:aws:elasticloadbalancing:us-east-1:123456789012:targetgroup/orders-api/0123456789abcdef",
            "containerName": "orders-api",
            "containerPort": 8080
          }
        ],
        "healthCheckGracePeriodSeconds": 60,
        "enableECSManagedTags": true,
        "propagateTags": "SERVICE",
        "tags": [
          {
            "key": "team",
            "value": "orders"
          }
        ]
      }
    }
  }
}
```
