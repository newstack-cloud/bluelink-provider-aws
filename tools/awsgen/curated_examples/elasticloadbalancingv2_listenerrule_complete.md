A complete AWS ElasticLoadBalancingV2 ListenerRule on an HTTPS listener that matches on host and HTTP method, signs users in through an OIDC identity provider, then forwards to a target group, with a URL rewrite and tags.

```blueprintlang
version "2025-11-02"

resource listenerRule: aws/elasticloadbalancingv2/listenerRule {
    metadata {
        displayName = "Orders admin rule"
    }
    spec {
        listenerArn = "arn:aws:elasticloadbalancing:us-east-1:123456789012:listener/app/orders-api/50dc6c495c0c9188/0467ef3c8400ae65"
        priority = 20
        conditions = [
            {
                field = "host-header",
                hostHeaderConfig = {
                    values = [
                        "admin.example.com"
                    ]
                }
            },
            {
                field = "http-request-method",
                httpRequestMethodConfig = {
                    values = [
                        "GET",
                        "POST"
                    ]
                }
            }
        ]
        actions = [
            {
                type = "authenticate-oidc",
                order = 1,
                authenticateOidcConfig = {
                    issuer = "https://idp.example.com",
                    authorizationEndpoint = "https://idp.example.com/oauth2/authorize",
                    tokenEndpoint = "https://idp.example.com/oauth2/token",
                    userInfoEndpoint = "https://idp.example.com/oauth2/userinfo",
                    clientId = "example-client-id",
                    clientSecret = "example-client-secret",
                    scope = "openid email",
                    onUnauthenticatedRequest = "authenticate"
                }
            },
            {
                type = "forward",
                order = 2,
                targetGroupArn = "arn:aws:elasticloadbalancing:us-east-1:123456789012:targetgroup/orders-admin/9683b2d02a6cabee"
            }
        ]
        transforms = [
            {
                type = "url-rewrite",
                urlRewriteConfig = {
                    rewrites = [
                        {
                            regex = "^/v1/(.*)$",
                            replace = "/$1"
                        }
                    ]
                }
            }
        ]
        tags = [
            {
                key = "service",
                value = "orders"
            }
        ]
    }
}
```

```yaml
version: "2025-11-02"
resources:
    listenerRule:
        type: aws/elasticloadbalancingv2/listenerRule
        metadata:
            displayName: Orders admin rule
        spec:
            listenerArn: arn:aws:elasticloadbalancing:us-east-1:123456789012:listener/app/orders-api/50dc6c495c0c9188/0467ef3c8400ae65
            priority: 20
            conditions:
                - field: host-header
                  hostHeaderConfig:
                    values:
                        - admin.example.com
                - field: http-request-method
                  httpRequestMethodConfig:
                    values:
                        - GET
                        - POST
            actions:
                - type: authenticate-oidc
                  order: 1
                  authenticateOidcConfig:
                    issuer: https://idp.example.com
                    authorizationEndpoint: https://idp.example.com/oauth2/authorize
                    tokenEndpoint: https://idp.example.com/oauth2/token
                    userInfoEndpoint: https://idp.example.com/oauth2/userinfo
                    clientId: example-client-id
                    clientSecret: example-client-secret
                    scope: openid email
                    onUnauthenticatedRequest: authenticate
                - type: forward
                  order: 2
                  targetGroupArn: arn:aws:elasticloadbalancing:us-east-1:123456789012:targetgroup/orders-admin/9683b2d02a6cabee
            transforms:
                - type: url-rewrite
                  urlRewriteConfig:
                    rewrites:
                        - regex: ^/v1/(.*)$
                          replace: /$1
            tags:
                - key: service
                  value: orders
```

```javascript
{
  "version": "2025-11-02",
  "resources": {
    "listenerRule": {
      "type": "aws/elasticloadbalancingv2/listenerRule",
      "metadata": {
        "displayName": "Orders admin rule"
      },
      "spec": {
        "listenerArn": "arn:aws:elasticloadbalancing:us-east-1:123456789012:listener/app/orders-api/50dc6c495c0c9188/0467ef3c8400ae65",
        "priority": 20,
        "conditions": [
          {
            "field": "host-header",
            "hostHeaderConfig": {
              "values": [
                "admin.example.com"
              ]
            }
          },
          {
            "field": "http-request-method",
            "httpRequestMethodConfig": {
              "values": [
                "GET",
                "POST"
              ]
            }
          }
        ],
        "actions": [
          {
            "type": "authenticate-oidc",
            "order": 1,
            "authenticateOidcConfig": {
              "issuer": "https://idp.example.com",
              "authorizationEndpoint": "https://idp.example.com/oauth2/authorize",
              "tokenEndpoint": "https://idp.example.com/oauth2/token",
              "userInfoEndpoint": "https://idp.example.com/oauth2/userinfo",
              "clientId": "example-client-id",
              "clientSecret": "example-client-secret",
              "scope": "openid email",
              "onUnauthenticatedRequest": "authenticate"
            }
          },
          {
            "type": "forward",
            "order": 2,
            "targetGroupArn": "arn:aws:elasticloadbalancing:us-east-1:123456789012:targetgroup/orders-admin/9683b2d02a6cabee"
          }
        ],
        "transforms": [
          {
            "type": "url-rewrite",
            "urlRewriteConfig": {
              "rewrites": [
                {
                  "regex": "^/v1/(.*)$",
                  "replace": "/$1"
                }
              ]
            }
          }
        ],
        "tags": [
          {
            "key": "service",
            "value": "orders"
          }
        ]
      }
    }
  }
}
```
