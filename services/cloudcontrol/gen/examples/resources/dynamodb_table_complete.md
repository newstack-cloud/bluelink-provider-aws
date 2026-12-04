A AWS DynamoDB Table configured with the full set of available properties.

```blueprintlang
version "2025-11-02"

resource table: aws/dynamodb/table {
    metadata {
        displayName = "AWS DynamoDB Table complete"
    }
    spec {
        attributeDefinitions = [
            {
                attributeName = "example-attribute-name",
                attributeType = "example-attribute-type"
            }
        ]
        billingMode = "PAY_PER_REQUEST"
        contributorInsightsSpecification = {
            enabled = false,
            mode = "ACCESSED_AND_THROTTLED_KEYS"
        }
        deletionProtectionEnabled = false
        globalSecondaryIndexes = [
            {
                contributorInsightsSpecification = {
                    enabled = false,
                    mode = "ACCESSED_AND_THROTTLED_KEYS"
                },
                indexName = "example-index-name",
                keySchema = [
                    {
                        attributeName = "example-attribute-name",
                        keyType = "example-key-type"
                    }
                ],
                onDemandThroughput = {
                    maxReadRequestUnits = 1,
                    maxWriteRequestUnits = 1
                },
                projection = {
                    nonKeyAttributes = [
                        "example-non-key-attribute"
                    ],
                    projectionType = "example-projection-type"
                },
                provisionedThroughput = {
                    readCapacityUnits = 1,
                    writeCapacityUnits = 1
                },
                warmThroughput = {
                    readUnitsPerSecond = 1,
                    writeUnitsPerSecond = 1
                }
            }
        ]
        importSourceSpecification = {
            inputCompressionType = "example-input-compression-type",
            inputFormat = "example-input-format",
            inputFormatOptions = {
                csv = {
                    delimiter = "example-delimiter",
                    headerList = [
                        "example-header-list"
                    ]
                }
            },
            s3BucketSource = {
                s3Bucket = "example-s3-bucket",
                s3BucketOwner = "example-s3-bucket-owner",
                s3KeyPrefix = "example-s3-key-prefix"
            }
        }
        keySchema = [
            {
                attributeName = "example-attribute-name",
                keyType = "example-key-type"
            }
        ]
        kinesisStreamSpecification = {
            approximateCreationDateTimePrecision = "MICROSECOND",
            streamArn = "example-stream-arn"
        }
        localSecondaryIndexes = [
            {
                indexName = "example-index-name",
                keySchema = [
                    {
                        attributeName = "example-attribute-name",
                        keyType = "example-key-type"
                    }
                ],
                projection = {
                    nonKeyAttributes = [
                        "example-non-key-attribute"
                    ],
                    projectionType = "example-projection-type"
                }
            }
        ]
        onDemandThroughput = {
            maxReadRequestUnits = 1,
            maxWriteRequestUnits = 1
        }
        pointInTimeRecoverySpecification = {
            pointInTimeRecoveryEnabled = false,
            recoveryPeriodInDays = 1
        }
        provisionedThroughput = {
            readCapacityUnits = 1,
            writeCapacityUnits = 1
        }
        resourcePolicy = {
            policyDocument = {
                statement = [
                    {
                        action = [
                            "s3:GetObject"
                        ],
                        effect = "Allow",
                        resource = "arn:aws:s3:::example-bucket/*"
                    }
                ],
                version = "2012-10-17"
            }
        }
        sseSpecification = {
            kmsMasterKeyId = "example-kms-master-key-id",
            sseEnabled = false,
            sseType = "example-sse-type"
        }
        streamSpecification = {
            resourcePolicy = {
                policyDocument = {
                    statement = [
                        {
                            action = [
                                "s3:GetObject"
                            ],
                            effect = "Allow",
                            resource = "arn:aws:s3:::example-bucket/*"
                        }
                    ],
                    version = "2012-10-17"
                }
            },
            streamViewType = "example-stream-view-type",
            tags = [
                {
                    key = "example-key",
                    value = "example-value"
                }
            ]
        }
        tableClass = "example-table-class"
        tableName = "orders"
        tags = [
            {
                key = "example-key",
                value = "example-value"
            }
        ]
        timeToLiveSpecification = {
            attributeName = "example-attribute-name",
            enabled = false
        }
        vectorIndexes = [
            {
                dimensions = 1,
                distanceFunction = "COSINE",
                indexName = "example-index-name",
                projection = {
                    nonKeyAttributes = [
                        "example-non-key-attribute"
                    ],
                    projectionType = "example-projection-type"
                },
                searchSchema = [
                    {
                        attributeName = "example-attribute-name",
                        searchSchemaElementType = "HASH"
                    }
                ],
                vectorAttribute = {
                    attributeName = "example-attribute-name"
                }
            }
        ]
        warmThroughput = {
            readUnitsPerSecond = 1,
            writeUnitsPerSecond = 1
        }
    }
}
```

```yaml
version: "2025-11-02"
resources:
    table:
        type: aws/dynamodb/table
        metadata:
            displayName: AWS DynamoDB Table complete
        spec:
            attributeDefinitions:
                - attributeName: example-attribute-name
                  attributeType: example-attribute-type
            billingMode: PAY_PER_REQUEST
            contributorInsightsSpecification:
                enabled: false
                mode: ACCESSED_AND_THROTTLED_KEYS
            deletionProtectionEnabled: false
            globalSecondaryIndexes:
                - contributorInsightsSpecification:
                    enabled: false
                    mode: ACCESSED_AND_THROTTLED_KEYS
                  indexName: example-index-name
                  keySchema:
                    - attributeName: example-attribute-name
                      keyType: example-key-type
                  onDemandThroughput:
                    maxReadRequestUnits: 1
                    maxWriteRequestUnits: 1
                  projection:
                    nonKeyAttributes:
                        - example-non-key-attribute
                    projectionType: example-projection-type
                  provisionedThroughput:
                    readCapacityUnits: 1
                    writeCapacityUnits: 1
                  warmThroughput:
                    readUnitsPerSecond: 1
                    writeUnitsPerSecond: 1
            importSourceSpecification:
                inputCompressionType: example-input-compression-type
                inputFormat: example-input-format
                inputFormatOptions:
                    csv:
                        delimiter: example-delimiter
                        headerList:
                            - example-header-list
                s3BucketSource:
                    s3Bucket: example-s3-bucket
                    s3BucketOwner: example-s3-bucket-owner
                    s3KeyPrefix: example-s3-key-prefix
            keySchema:
                - attributeName: example-attribute-name
                  keyType: example-key-type
            kinesisStreamSpecification:
                approximateCreationDateTimePrecision: MICROSECOND
                streamArn: example-stream-arn
            localSecondaryIndexes:
                - indexName: example-index-name
                  keySchema:
                    - attributeName: example-attribute-name
                      keyType: example-key-type
                  projection:
                    nonKeyAttributes:
                        - example-non-key-attribute
                    projectionType: example-projection-type
            onDemandThroughput:
                maxReadRequestUnits: 1
                maxWriteRequestUnits: 1
            pointInTimeRecoverySpecification:
                pointInTimeRecoveryEnabled: false
                recoveryPeriodInDays: 1
            provisionedThroughput:
                readCapacityUnits: 1
                writeCapacityUnits: 1
            resourcePolicy:
                policyDocument:
                    statement:
                        - action:
                            - s3:GetObject
                          effect: Allow
                          resource: arn:aws:s3:::example-bucket/*
                    version: "2012-10-17"
            sseSpecification:
                kmsMasterKeyId: example-kms-master-key-id
                sseEnabled: false
                sseType: example-sse-type
            streamSpecification:
                resourcePolicy:
                    policyDocument:
                        statement:
                            - action:
                                - s3:GetObject
                              effect: Allow
                              resource: arn:aws:s3:::example-bucket/*
                        version: "2012-10-17"
                streamViewType: example-stream-view-type
                tags:
                    - key: example-key
                      value: example-value
            tableClass: example-table-class
            tableName: orders
            tags:
                - key: example-key
                  value: example-value
            timeToLiveSpecification:
                attributeName: example-attribute-name
                enabled: false
            vectorIndexes:
                - dimensions: 1
                  distanceFunction: COSINE
                  indexName: example-index-name
                  projection:
                    nonKeyAttributes:
                        - example-non-key-attribute
                    projectionType: example-projection-type
                  searchSchema:
                    - attributeName: example-attribute-name
                      searchSchemaElementType: HASH
                  vectorAttribute:
                    attributeName: example-attribute-name
            warmThroughput:
                readUnitsPerSecond: 1
                writeUnitsPerSecond: 1
```

```javascript
{
  "version": "2025-11-02",
  "resources": {
    "table": {
      "type": "aws/dynamodb/table",
      "metadata": {
        "displayName": "AWS DynamoDB Table complete"
      },
      "spec": {
        "attributeDefinitions": [
          {
            "attributeName": "example-attribute-name",
            "attributeType": "example-attribute-type"
          }
        ],
        "billingMode": "PAY_PER_REQUEST",
        "contributorInsightsSpecification": {
          "enabled": false,
          "mode": "ACCESSED_AND_THROTTLED_KEYS"
        },
        "deletionProtectionEnabled": false,
        "globalSecondaryIndexes": [
          {
            "contributorInsightsSpecification": {
              "enabled": false,
              "mode": "ACCESSED_AND_THROTTLED_KEYS"
            },
            "indexName": "example-index-name",
            "keySchema": [
              {
                "attributeName": "example-attribute-name",
                "keyType": "example-key-type"
              }
            ],
            "onDemandThroughput": {
              "maxReadRequestUnits": 1,
              "maxWriteRequestUnits": 1
            },
            "projection": {
              "nonKeyAttributes": [
                "example-non-key-attribute"
              ],
              "projectionType": "example-projection-type"
            },
            "provisionedThroughput": {
              "readCapacityUnits": 1,
              "writeCapacityUnits": 1
            },
            "warmThroughput": {
              "readUnitsPerSecond": 1,
              "writeUnitsPerSecond": 1
            }
          }
        ],
        "importSourceSpecification": {
          "inputCompressionType": "example-input-compression-type",
          "inputFormat": "example-input-format",
          "inputFormatOptions": {
            "csv": {
              "delimiter": "example-delimiter",
              "headerList": [
                "example-header-list"
              ]
            }
          },
          "s3BucketSource": {
            "s3Bucket": "example-s3-bucket",
            "s3BucketOwner": "example-s3-bucket-owner",
            "s3KeyPrefix": "example-s3-key-prefix"
          }
        },
        "keySchema": [
          {
            "attributeName": "example-attribute-name",
            "keyType": "example-key-type"
          }
        ],
        "kinesisStreamSpecification": {
          "approximateCreationDateTimePrecision": "MICROSECOND",
          "streamArn": "example-stream-arn"
        },
        "localSecondaryIndexes": [
          {
            "indexName": "example-index-name",
            "keySchema": [
              {
                "attributeName": "example-attribute-name",
                "keyType": "example-key-type"
              }
            ],
            "projection": {
              "nonKeyAttributes": [
                "example-non-key-attribute"
              ],
              "projectionType": "example-projection-type"
            }
          }
        ],
        "onDemandThroughput": {
          "maxReadRequestUnits": 1,
          "maxWriteRequestUnits": 1
        },
        "pointInTimeRecoverySpecification": {
          "pointInTimeRecoveryEnabled": false,
          "recoveryPeriodInDays": 1
        },
        "provisionedThroughput": {
          "readCapacityUnits": 1,
          "writeCapacityUnits": 1
        },
        "resourcePolicy": {
          "policyDocument": {
            "statement": [
              {
                "action": [
                  "s3:GetObject"
                ],
                "effect": "Allow",
                "resource": "arn:aws:s3:::example-bucket/*"
              }
            ],
            "version": "2012-10-17"
          }
        },
        "sseSpecification": {
          "kmsMasterKeyId": "example-kms-master-key-id",
          "sseEnabled": false,
          "sseType": "example-sse-type"
        },
        "streamSpecification": {
          "resourcePolicy": {
            "policyDocument": {
              "statement": [
                {
                  "action": [
                    "s3:GetObject"
                  ],
                  "effect": "Allow",
                  "resource": "arn:aws:s3:::example-bucket/*"
                }
              ],
              "version": "2012-10-17"
            }
          },
          "streamViewType": "example-stream-view-type",
          "tags": [
            {
              "key": "example-key",
              "value": "example-value"
            }
          ]
        },
        "tableClass": "example-table-class",
        "tableName": "orders",
        "tags": [
          {
            "key": "example-key",
            "value": "example-value"
          }
        ],
        "timeToLiveSpecification": {
          "attributeName": "example-attribute-name",
          "enabled": false
        },
        "vectorIndexes": [
          {
            "dimensions": 1,
            "distanceFunction": "COSINE",
            "indexName": "example-index-name",
            "projection": {
              "nonKeyAttributes": [
                "example-non-key-attribute"
              ],
              "projectionType": "example-projection-type"
            },
            "searchSchema": [
              {
                "attributeName": "example-attribute-name",
                "searchSchemaElementType": "HASH"
              }
            ],
            "vectorAttribute": {
              "attributeName": "example-attribute-name"
            }
          }
        ],
        "warmThroughput": {
          "readUnitsPerSecond": 1,
          "writeUnitsPerSecond": 1
        }
      }
    }
  }
}
```
