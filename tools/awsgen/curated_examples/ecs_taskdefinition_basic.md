A basic AWS ECS TaskDefinition for Fargate, with one essential container.

```blueprintlang
version "2025-11-02"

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
```

```yaml
version: "2025-11-02"
resources:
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
```

```javascript
{
  "version": "2025-11-02",
  "resources": {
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
    }
  }
}
```
