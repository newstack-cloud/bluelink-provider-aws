A AWS ElasticLoadBalancingV2 Listener configured with the full set of available properties.

```blueprintlang
version "2025-11-02"

resource listener: aws/elasticloadbalancingv2/listener {
    metadata {
        displayName = "AWS ElasticLoadBalancingV2 Listener complete"
    }
    spec {
        alpnPolicy = [
            "example-alpn-policy"
        ]
        certificates = [
            {
                certificateArn = "example-certificate-arn"
            }
        ]
        defaultActions = [
            {
                authenticateCognitoConfig = {
                    authenticationRequestExtraParams = {
                        example = "example-authentication-request-extra-params"
                    },
                    onUnauthenticatedRequest = "example-on-unauthenticated-request",
                    scope = "example-scope",
                    sessionCookieName = "example-session-cookie-name",
                    sessionTimeout = "example-session-timeout",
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
                    sessionTimeout = "example-session-timeout",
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
        listenerAttributes = [
            {
                key = "example-key",
                value = "example-value"
            }
        ]
        loadBalancerArn = "example-load-balancer-arn"
        mutualAuthentication = {
            advertiseTrustStoreCaNames = "example-advertise-trust-store-ca-names",
            ignoreClientCertificateExpiry = false,
            mode = "example-mode",
            trustStoreArn = "example-trust-store-arn"
        }
        port = 1
        protocol = "example-protocol"
        sslPolicy = "example-ssl-policy"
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
    listener:
        type: aws/elasticloadbalancingv2/listener
        metadata:
            displayName: AWS ElasticLoadBalancingV2 Listener complete
        spec:
            alpnPolicy:
                - example-alpn-policy
            certificates:
                - certificateArn: example-certificate-arn
            defaultActions:
                - authenticateCognitoConfig:
                    authenticationRequestExtraParams:
                        example: example-authentication-request-extra-params
                    onUnauthenticatedRequest: example-on-unauthenticated-request
                    scope: example-scope
                    sessionCookieName: example-session-cookie-name
                    sessionTimeout: example-session-timeout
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
                    sessionTimeout: example-session-timeout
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
            listenerAttributes:
                - key: example-key
                  value: example-value
            loadBalancerArn: example-load-balancer-arn
            mutualAuthentication:
                advertiseTrustStoreCaNames: example-advertise-trust-store-ca-names
                ignoreClientCertificateExpiry: false
                mode: example-mode
                trustStoreArn: example-trust-store-arn
            port: 1
            protocol: example-protocol
            sslPolicy: example-ssl-policy
            tags:
                - key: example-key
                  value: example-value
```

```javascript
{
  "version": "2025-11-02",
  "resources": {
    "listener": {
      "type": "aws/elasticloadbalancingv2/listener",
      "metadata": {
        "displayName": "AWS ElasticLoadBalancingV2 Listener complete"
      },
      "spec": {
        "alpnPolicy": [
          "example-alpn-policy"
        ],
        "certificates": [
          {
            "certificateArn": "example-certificate-arn"
          }
        ],
        "defaultActions": [
          {
            "authenticateCognitoConfig": {
              "authenticationRequestExtraParams": {
                "example": "example-authentication-request-extra-params"
              },
              "onUnauthenticatedRequest": "example-on-unauthenticated-request",
              "scope": "example-scope",
              "sessionCookieName": "example-session-cookie-name",
              "sessionTimeout": "example-session-timeout",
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
              "sessionTimeout": "example-session-timeout",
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
        "listenerAttributes": [
          {
            "key": "example-key",
            "value": "example-value"
          }
        ],
        "loadBalancerArn": "example-load-balancer-arn",
        "mutualAuthentication": {
          "advertiseTrustStoreCaNames": "example-advertise-trust-store-ca-names",
          "ignoreClientCertificateExpiry": false,
          "mode": "example-mode",
          "trustStoreArn": "example-trust-store-arn"
        },
        "port": 1,
        "protocol": "example-protocol",
        "sslPolicy": "example-ssl-policy",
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
