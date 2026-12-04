A basic AWS ECS Service running two Fargate tasks, referencing a cluster and a task definition in the same blueprint. The deployment circuit breaker is on with rollback, so a deployment whose tasks never become healthy fails, and an update rolls back to the last working deployment, instead of hanging.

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
        cpu = "256"
        memory = "512"
        executionRoleArn = "arn:aws:iam::123456789012:role/orders-api-execution-role"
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
                ]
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
        desiredCount = 2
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
        deploymentConfiguration = {
            deploymentCircuitBreaker = {
                enable = true,
                rollback = true
            }
        }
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
            cpu: "256"
            memory: "512"
            executionRoleArn: arn:aws:iam::123456789012:role/orders-api-execution-role
            containerDefinitions:
                - name: orders-api
                  image: 123456789012.dkr.ecr.us-east-1.amazonaws.com/orders-api:1.0.0
                  essential: true
                  portMappings:
                      - containerPort: 8080
                        protocol: tcp
    service:
        type: aws/ecs/service
        metadata:
            displayName: Orders API service
        spec:
            serviceName: orders-api
            cluster: "${cluster.spec.arn}"
            taskDefinition: "${taskDefinition.spec.taskDefinitionArn}"
            launchType: FARGATE
            desiredCount: 2
            networkConfiguration:
                awsvpcConfiguration:
                    subnets:
                        - subnet-0123456789abcdef0
                        - subnet-0fedcba9876543210
                    securityGroups:
                        - sg-0123456789abcdef0
                    assignPublicIp: DISABLED
            deploymentConfiguration:
                deploymentCircuitBreaker:
                    enable: true
                    rollback: true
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
        "cpu": "256",
        "memory": "512",
        "executionRoleArn": "arn:aws:iam::123456789012:role/orders-api-execution-role",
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
            ]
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
        "desiredCount": 2,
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
        "deploymentConfiguration": {
          "deploymentCircuitBreaker": {
            "enable": true,
            "rollback": true
          }
        }
      }
    }
  }
}
```
