A AWS ApplicationAutoScaling ScalingPolicy configured with the full set of available properties.

```blueprintlang
version "2025-11-02"

resource scalingPolicy: aws/applicationautoscaling/scalingPolicy {
    metadata {
        displayName = "AWS ApplicationAutoScaling ScalingPolicy complete"
    }
    spec {
        policyName = "example-policy-name"
        policyType = "example-policy-type"
        predictiveScalingPolicyConfiguration = {
            maxCapacityBreachBehavior = "example-max-capacity-breach-behavior",
            maxCapacityBuffer = 1,
            metricSpecifications = [
                {
                    customizedCapacityMetricSpecification = {
                        metricDataQueries = [
                            {
                                expression = "example-expression",
                                id = "example-id",
                                label = "example-label",
                                metricStat = {
                                    metric = {
                                        dimensions = [
                                            {
                                                name = "example-name",
                                                value = "example-value"
                                            }
                                        ],
                                        metricName = "example-metric-name",
                                        namespace = "example-namespace"
                                    },
                                    stat = "example-stat",
                                    unit = "example-unit"
                                },
                                returnData = false
                            }
                        ]
                    },
                    customizedLoadMetricSpecification = {
                        metricDataQueries = [
                            {
                                expression = "example-expression",
                                id = "example-id",
                                label = "example-label",
                                metricStat = {
                                    metric = {
                                        dimensions = [
                                            {
                                                name = "example-name",
                                                value = "example-value"
                                            }
                                        ],
                                        metricName = "example-metric-name",
                                        namespace = "example-namespace"
                                    },
                                    stat = "example-stat",
                                    unit = "example-unit"
                                },
                                returnData = false
                            }
                        ]
                    },
                    customizedScalingMetricSpecification = {
                        metricDataQueries = [
                            {
                                expression = "example-expression",
                                id = "example-id",
                                label = "example-label",
                                metricStat = {
                                    metric = {
                                        dimensions = [
                                            {
                                                name = "example-name",
                                                value = "example-value"
                                            }
                                        ],
                                        metricName = "example-metric-name",
                                        namespace = "example-namespace"
                                    },
                                    stat = "example-stat",
                                    unit = "example-unit"
                                },
                                returnData = false
                            }
                        ]
                    },
                    predefinedLoadMetricSpecification = {
                        predefinedMetricType = "example-predefined-metric-type",
                        resourceLabel = "example-resource-label"
                    },
                    predefinedMetricPairSpecification = {
                        predefinedMetricType = "example-predefined-metric-type",
                        resourceLabel = "example-resource-label"
                    },
                    predefinedScalingMetricSpecification = {
                        predefinedMetricType = "example-predefined-metric-type",
                        resourceLabel = "example-resource-label"
                    },
                    targetValue = 1
                }
            ],
            mode = "example-mode",
            schedulingBufferTime = 1
        }
        resourceId = "example-resource-id"
        scalableDimension = "example-scalable-dimension"
        scalingTargetId = "example-scaling-target-id"
        serviceNamespace = "example-service-namespace"
        stepScalingPolicyConfiguration = {
            adjustmentType = "example-adjustment-type",
            cooldown = 1,
            metricAggregationType = "example-metric-aggregation-type",
            minAdjustmentMagnitude = 1,
            stepAdjustments = [
                {
                    metricIntervalLowerBound = 1,
                    metricIntervalUpperBound = 1,
                    scalingAdjustment = 1
                }
            ]
        }
        targetTrackingScalingPolicyConfiguration = {
            customizedMetricSpecification = {
                dimensions = [
                    {
                        name = "example-name",
                        value = "example-value"
                    }
                ],
                metricName = "example-metric-name",
                metrics = [
                    {
                        expression = "example-expression",
                        id = "example-id",
                        label = "example-label",
                        metricStat = {
                            metric = {
                                dimensions = [
                                    {
                                        name = "example-name",
                                        value = "example-value"
                                    }
                                ],
                                metricName = "example-metric-name",
                                namespace = "example-namespace"
                            },
                            stat = "example-stat",
                            unit = "example-unit"
                        },
                        returnData = false
                    }
                ],
                namespace = "example-namespace",
                statistic = "example-statistic",
                unit = "example-unit"
            },
            disableScaleIn = false,
            predefinedMetricSpecification = {
                predefinedMetricType = "example-predefined-metric-type",
                resourceLabel = "example-resource-label"
            },
            scaleInCooldown = 1,
            scaleOutCooldown = 1,
            targetValue = 1
        }
    }
}
```

```yaml
version: "2025-11-02"
resources:
    scalingPolicy:
        type: aws/applicationautoscaling/scalingPolicy
        metadata:
            displayName: AWS ApplicationAutoScaling ScalingPolicy complete
        spec:
            policyName: example-policy-name
            policyType: example-policy-type
            predictiveScalingPolicyConfiguration:
                maxCapacityBreachBehavior: example-max-capacity-breach-behavior
                maxCapacityBuffer: 1
                metricSpecifications:
                    - customizedCapacityMetricSpecification:
                        metricDataQueries:
                            - expression: example-expression
                              id: example-id
                              label: example-label
                              metricStat:
                                metric:
                                    dimensions:
                                        - name: example-name
                                          value: example-value
                                    metricName: example-metric-name
                                    namespace: example-namespace
                                stat: example-stat
                                unit: example-unit
                              returnData: false
                      customizedLoadMetricSpecification:
                        metricDataQueries:
                            - expression: example-expression
                              id: example-id
                              label: example-label
                              metricStat:
                                metric:
                                    dimensions:
                                        - name: example-name
                                          value: example-value
                                    metricName: example-metric-name
                                    namespace: example-namespace
                                stat: example-stat
                                unit: example-unit
                              returnData: false
                      customizedScalingMetricSpecification:
                        metricDataQueries:
                            - expression: example-expression
                              id: example-id
                              label: example-label
                              metricStat:
                                metric:
                                    dimensions:
                                        - name: example-name
                                          value: example-value
                                    metricName: example-metric-name
                                    namespace: example-namespace
                                stat: example-stat
                                unit: example-unit
                              returnData: false
                      predefinedLoadMetricSpecification:
                        predefinedMetricType: example-predefined-metric-type
                        resourceLabel: example-resource-label
                      predefinedMetricPairSpecification:
                        predefinedMetricType: example-predefined-metric-type
                        resourceLabel: example-resource-label
                      predefinedScalingMetricSpecification:
                        predefinedMetricType: example-predefined-metric-type
                        resourceLabel: example-resource-label
                      targetValue: 1
                mode: example-mode
                schedulingBufferTime: 1
            resourceId: example-resource-id
            scalableDimension: example-scalable-dimension
            scalingTargetId: example-scaling-target-id
            serviceNamespace: example-service-namespace
            stepScalingPolicyConfiguration:
                adjustmentType: example-adjustment-type
                cooldown: 1
                metricAggregationType: example-metric-aggregation-type
                minAdjustmentMagnitude: 1
                stepAdjustments:
                    - metricIntervalLowerBound: 1
                      metricIntervalUpperBound: 1
                      scalingAdjustment: 1
            targetTrackingScalingPolicyConfiguration:
                customizedMetricSpecification:
                    dimensions:
                        - name: example-name
                          value: example-value
                    metricName: example-metric-name
                    metrics:
                        - expression: example-expression
                          id: example-id
                          label: example-label
                          metricStat:
                            metric:
                                dimensions:
                                    - name: example-name
                                      value: example-value
                                metricName: example-metric-name
                                namespace: example-namespace
                            stat: example-stat
                            unit: example-unit
                          returnData: false
                    namespace: example-namespace
                    statistic: example-statistic
                    unit: example-unit
                disableScaleIn: false
                predefinedMetricSpecification:
                    predefinedMetricType: example-predefined-metric-type
                    resourceLabel: example-resource-label
                scaleInCooldown: 1
                scaleOutCooldown: 1
                targetValue: 1
```

```javascript
{
  "version": "2025-11-02",
  "resources": {
    "scalingPolicy": {
      "type": "aws/applicationautoscaling/scalingPolicy",
      "metadata": {
        "displayName": "AWS ApplicationAutoScaling ScalingPolicy complete"
      },
      "spec": {
        "policyName": "example-policy-name",
        "policyType": "example-policy-type",
        "predictiveScalingPolicyConfiguration": {
          "maxCapacityBreachBehavior": "example-max-capacity-breach-behavior",
          "maxCapacityBuffer": 1,
          "metricSpecifications": [
            {
              "customizedCapacityMetricSpecification": {
                "metricDataQueries": [
                  {
                    "expression": "example-expression",
                    "id": "example-id",
                    "label": "example-label",
                    "metricStat": {
                      "metric": {
                        "dimensions": [
                          {
                            "name": "example-name",
                            "value": "example-value"
                          }
                        ],
                        "metricName": "example-metric-name",
                        "namespace": "example-namespace"
                      },
                      "stat": "example-stat",
                      "unit": "example-unit"
                    },
                    "returnData": false
                  }
                ]
              },
              "customizedLoadMetricSpecification": {
                "metricDataQueries": [
                  {
                    "expression": "example-expression",
                    "id": "example-id",
                    "label": "example-label",
                    "metricStat": {
                      "metric": {
                        "dimensions": [
                          {
                            "name": "example-name",
                            "value": "example-value"
                          }
                        ],
                        "metricName": "example-metric-name",
                        "namespace": "example-namespace"
                      },
                      "stat": "example-stat",
                      "unit": "example-unit"
                    },
                    "returnData": false
                  }
                ]
              },
              "customizedScalingMetricSpecification": {
                "metricDataQueries": [
                  {
                    "expression": "example-expression",
                    "id": "example-id",
                    "label": "example-label",
                    "metricStat": {
                      "metric": {
                        "dimensions": [
                          {
                            "name": "example-name",
                            "value": "example-value"
                          }
                        ],
                        "metricName": "example-metric-name",
                        "namespace": "example-namespace"
                      },
                      "stat": "example-stat",
                      "unit": "example-unit"
                    },
                    "returnData": false
                  }
                ]
              },
              "predefinedLoadMetricSpecification": {
                "predefinedMetricType": "example-predefined-metric-type",
                "resourceLabel": "example-resource-label"
              },
              "predefinedMetricPairSpecification": {
                "predefinedMetricType": "example-predefined-metric-type",
                "resourceLabel": "example-resource-label"
              },
              "predefinedScalingMetricSpecification": {
                "predefinedMetricType": "example-predefined-metric-type",
                "resourceLabel": "example-resource-label"
              },
              "targetValue": 1
            }
          ],
          "mode": "example-mode",
          "schedulingBufferTime": 1
        },
        "resourceId": "example-resource-id",
        "scalableDimension": "example-scalable-dimension",
        "scalingTargetId": "example-scaling-target-id",
        "serviceNamespace": "example-service-namespace",
        "stepScalingPolicyConfiguration": {
          "adjustmentType": "example-adjustment-type",
          "cooldown": 1,
          "metricAggregationType": "example-metric-aggregation-type",
          "minAdjustmentMagnitude": 1,
          "stepAdjustments": [
            {
              "metricIntervalLowerBound": 1,
              "metricIntervalUpperBound": 1,
              "scalingAdjustment": 1
            }
          ]
        },
        "targetTrackingScalingPolicyConfiguration": {
          "customizedMetricSpecification": {
            "dimensions": [
              {
                "name": "example-name",
                "value": "example-value"
              }
            ],
            "metricName": "example-metric-name",
            "metrics": [
              {
                "expression": "example-expression",
                "id": "example-id",
                "label": "example-label",
                "metricStat": {
                  "metric": {
                    "dimensions": [
                      {
                        "name": "example-name",
                        "value": "example-value"
                      }
                    ],
                    "metricName": "example-metric-name",
                    "namespace": "example-namespace"
                  },
                  "stat": "example-stat",
                  "unit": "example-unit"
                },
                "returnData": false
              }
            ],
            "namespace": "example-namespace",
            "statistic": "example-statistic",
            "unit": "example-unit"
          },
          "disableScaleIn": false,
          "predefinedMetricSpecification": {
            "predefinedMetricType": "example-predefined-metric-type",
            "resourceLabel": "example-resource-label"
          },
          "scaleInCooldown": 1,
          "scaleOutCooldown": 1,
          "targetValue": 1
        }
      }
    }
  }
}
```
