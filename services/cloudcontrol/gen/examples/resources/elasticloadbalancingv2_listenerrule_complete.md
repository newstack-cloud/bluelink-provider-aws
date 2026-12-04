A AWS ElasticLoadBalancingV2 ListenerRule configured with the full set of available properties.

```blueprintlang
version "2025-11-02"

resource listenerRule: aws/elasticloadbalancingv2/listenerRule {
    metadata {
        displayName = "AWS ElasticLoadBalancingV2 ListenerRule complete"
    }
    spec {
        actions = [
            {
                authenticateCognitoConfig = {
                    authenticationRequestExtraParams = {
                        example = "example-authentication-request-extra-params"
                    },
                    onUnauthenticatedRequest = "example-on-unauthenticated-request",
                    scope = "example-scope",
                    sessionCookieName = "example-session-cookie-name",
                    sessionTimeout = 1,
                    userPoolArn = "example-user-pool-arn",
                    userPoolClientId = "example-user-pool-client-id",
                    userPoolDomain = "example-user-pool-domain"
                },
                authenticateOidcConfig = {
                    authenticationRequestExtraParams = {
                        example = "example-authentication-request-extra-params"
                    },
                    authorizationEndpoint = "example-authorization-endpoint",
                    clientId = "example-client-id",
                    clientSecret = "example-client-secret",
                    issuer = "example-issuer",
                    onUnauthenticatedRequest = "example-on-unauthenticated-request",
                    scope = "example-scope",
                    sessionCookieName = "example-session-cookie-name",
                    sessionTimeout = 1,
                    tokenEndpoint = "example-token-endpoint",
                    useExistingClientSecret = false,
                    userInfoEndpoint = "example-user-info-endpoint"
                },
                fixedResponseConfig = {
                    contentType = "example-content-type",
                    messageBody = "example-message-body",
                    statusCode = "example-status-code"
                },
                forwardConfig = {
                    targetGroupStickinessConfig = {
                        durationSeconds = 1,
                        enabled = false
                    },
                    targetGroups = [
                        {
                            targetGroupArn = "example-target-group-arn",
                            weight = 1
                        }
                    ]
                },
                jwtValidationConfig = {
                    additionalClaims = [
                        {
                            format = "example-format",
                            name = "example-name",
                            values = [
                                "example-value"
                            ]
                        }
                    ],
                    issuer = "example-issuer",
                    jwksEndpoint = "example-jwks-endpoint"
                },
                order = 1,
                redirectConfig = {
                    host = "example-host",
                    path = "example-path",
                    port = "example-port",
                    protocol = "example-protocol",
                    query = "example-query",
                    statusCode = "example-status-code"
                },
                targetGroupArn = "example-target-group-arn",
                type = "example-type"
            }
        ]
        conditions = [
            {
                field = "example-field",
                hostHeaderConfig = {
                    regexValues = [
                        "example-regex-value"
                    ],
                    values = [
                        "example-value"
                    ]
                },
                httpHeaderConfig = {
                    httpHeaderName = "example-http-header-name",
                    regexValues = [
                        "example-regex-value"
                    ],
                    values = [
                        "example-value"
                    ]
                },
                httpRequestMethodConfig = {
                    values = [
                        "example-value"
                    ]
                },
                pathPatternConfig = {
                    regexValues = [
                        "example-regex-value"
                    ],
                    values = [
                        "example-value"
                    ]
                },
                queryStringConfig = {
                    values = [
                        {
                            key = "example-key",
                            value = "example-value"
                        }
                    ]
                },
                regexValues = [
                    "example-regex-value"
                ],
                sourceIpConfig = {
                    ipAddressType = "example-ip-address-type",
                    values = [
                        "example-value"
                    ]
                },
                values = [
                    "example-value"
                ]
            }
        ]
        listenerArn = "example-listener-arn"
        priority = 1
        tags = [
            {
                key = "example-key",
                value = "example-value"
            }
        ]
        transforms = [
            {
                hostHeaderRewriteConfig = {
                    rewrites = [
                        {
                            regex = "example-regex",
                            replace = "example-replace"
                        }
                    ]
                },
                type = "example-type",
                urlRewriteConfig = {
                    rewrites = [
                        {
                            regex = "example-regex",
                            replace = "example-replace"
                        }
                    ]
                }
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
            displayName: AWS ElasticLoadBalancingV2 ListenerRule complete
        spec:
            actions:
                - authenticateCognitoConfig:
                    authenticationRequestExtraParams:
                        example: example-authentication-request-extra-params
                    onUnauthenticatedRequest: example-on-unauthenticated-request
                    scope: example-scope
                    sessionCookieName: example-session-cookie-name
                    sessionTimeout: 1
                    userPoolArn: example-user-pool-arn
                    userPoolClientId: example-user-pool-client-id
                    userPoolDomain: example-user-pool-domain
                  authenticateOidcConfig:
                    authenticationRequestExtraParams:
                        example: example-authentication-request-extra-params
                    authorizationEndpoint: example-authorization-endpoint
                    clientId: example-client-id
                    clientSecret: example-client-secret
                    issuer: example-issuer
                    onUnauthenticatedRequest: example-on-unauthenticated-request
                    scope: example-scope
                    sessionCookieName: example-session-cookie-name
                    sessionTimeout: 1
                    tokenEndpoint: example-token-endpoint
                    useExistingClientSecret: false
                    userInfoEndpoint: example-user-info-endpoint
                  fixedResponseConfig:
                    contentType: example-content-type
                    messageBody: example-message-body
                    statusCode: example-status-code
                  forwardConfig:
                    targetGroupStickinessConfig:
                        durationSeconds: 1
                        enabled: false
                    targetGroups:
                        - targetGroupArn: example-target-group-arn
                          weight: 1
                  jwtValidationConfig:
                    additionalClaims:
                        - format: example-format
                          name: example-name
                          values:
                            - example-value
                    issuer: example-issuer
                    jwksEndpoint: example-jwks-endpoint
                  order: 1
                  redirectConfig:
                    host: example-host
                    path: example-path
                    port: example-port
                    protocol: example-protocol
                    query: example-query
                    statusCode: example-status-code
                  targetGroupArn: example-target-group-arn
                  type: example-type
            conditions:
                - field: example-field
                  hostHeaderConfig:
                    regexValues:
                        - example-regex-value
                    values:
                        - example-value
                  httpHeaderConfig:
                    httpHeaderName: example-http-header-name
                    regexValues:
                        - example-regex-value
                    values:
                        - example-value
                  httpRequestMethodConfig:
                    values:
                        - example-value
                  pathPatternConfig:
                    regexValues:
                        - example-regex-value
                    values:
                        - example-value
                  queryStringConfig:
                    values:
                        - key: example-key
                          value: example-value
                  regexValues:
                    - example-regex-value
                  sourceIpConfig:
                    ipAddressType: example-ip-address-type
                    values:
                        - example-value
                  values:
                    - example-value
            listenerArn: example-listener-arn
            priority: 1
            tags:
                - key: example-key
                  value: example-value
            transforms:
                - hostHeaderRewriteConfig:
                    rewrites:
                        - regex: example-regex
                          replace: example-replace
                  type: example-type
                  urlRewriteConfig:
                    rewrites:
                        - regex: example-regex
                          replace: example-replace
```

```javascript
{
  "version": "2025-11-02",
  "resources": {
    "listenerRule": {
      "type": "aws/elasticloadbalancingv2/listenerRule",
      "metadata": {
        "displayName": "AWS ElasticLoadBalancingV2 ListenerRule complete"
      },
      "spec": {
        "actions": [
          {
            "authenticateCognitoConfig": {
              "authenticationRequestExtraParams": {
                "example": "example-authentication-request-extra-params"
              },
              "onUnauthenticatedRequest": "example-on-unauthenticated-request",
              "scope": "example-scope",
              "sessionCookieName": "example-session-cookie-name",
              "sessionTimeout": 1,
              "userPoolArn": "example-user-pool-arn",
              "userPoolClientId": "example-user-pool-client-id",
              "userPoolDomain": "example-user-pool-domain"
            },
            "authenticateOidcConfig": {
              "authenticationRequestExtraParams": {
                "example": "example-authentication-request-extra-params"
              },
              "authorizationEndpoint": "example-authorization-endpoint",
              "clientId": "example-client-id",
              "clientSecret": "example-client-secret",
              "issuer": "example-issuer",
              "onUnauthenticatedRequest": "example-on-unauthenticated-request",
              "scope": "example-scope",
              "sessionCookieName": "example-session-cookie-name",
              "sessionTimeout": 1,
              "tokenEndpoint": "example-token-endpoint",
              "useExistingClientSecret": false,
              "userInfoEndpoint": "example-user-info-endpoint"
            },
            "fixedResponseConfig": {
              "contentType": "example-content-type",
              "messageBody": "example-message-body",
              "statusCode": "example-status-code"
            },
            "forwardConfig": {
              "targetGroupStickinessConfig": {
                "durationSeconds": 1,
                "enabled": false
              },
              "targetGroups": [
                {
                  "targetGroupArn": "example-target-group-arn",
                  "weight": 1
                }
              ]
            },
            "jwtValidationConfig": {
              "additionalClaims": [
                {
                  "format": "example-format",
                  "name": "example-name",
                  "values": [
                    "example-value"
                  ]
                }
              ],
              "issuer": "example-issuer",
              "jwksEndpoint": "example-jwks-endpoint"
            },
            "order": 1,
            "redirectConfig": {
              "host": "example-host",
              "path": "example-path",
              "port": "example-port",
              "protocol": "example-protocol",
              "query": "example-query",
              "statusCode": "example-status-code"
            },
            "targetGroupArn": "example-target-group-arn",
            "type": "example-type"
          }
        ],
        "conditions": [
          {
            "field": "example-field",
            "hostHeaderConfig": {
              "regexValues": [
                "example-regex-value"
              ],
              "values": [
                "example-value"
              ]
            },
            "httpHeaderConfig": {
              "httpHeaderName": "example-http-header-name",
              "regexValues": [
                "example-regex-value"
              ],
              "values": [
                "example-value"
              ]
            },
            "httpRequestMethodConfig": {
              "values": [
                "example-value"
              ]
            },
            "pathPatternConfig": {
              "regexValues": [
                "example-regex-value"
              ],
              "values": [
                "example-value"
              ]
            },
            "queryStringConfig": {
              "values": [
                {
                  "key": "example-key",
                  "value": "example-value"
                }
              ]
            },
            "regexValues": [
              "example-regex-value"
            ],
            "sourceIpConfig": {
              "ipAddressType": "example-ip-address-type",
              "values": [
                "example-value"
              ]
            },
            "values": [
              "example-value"
            ]
          }
        ],
        "listenerArn": "example-listener-arn",
        "priority": 1,
        "tags": [
          {
            "key": "example-key",
            "value": "example-value"
          }
        ],
        "transforms": [
          {
            "hostHeaderRewriteConfig": {
              "rewrites": [
                {
                  "regex": "example-regex",
                  "replace": "example-replace"
                }
              ]
            },
            "type": "example-type",
            "urlRewriteConfig": {
              "rewrites": [
                {
                  "regex": "example-regex",
                  "replace": "example-replace"
                }
              ]
            }
          }
        ]
      }
    }
  }
}
```
