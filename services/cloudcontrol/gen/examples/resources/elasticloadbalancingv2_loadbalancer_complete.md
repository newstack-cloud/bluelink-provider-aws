A AWS ElasticLoadBalancingV2 LoadBalancer configured with the full set of available properties.

```blueprintlang
version "2025-11-02"

resource loadBalancer: aws/elasticloadbalancingv2/loadBalancer {
    metadata {
        displayName = "AWS ElasticLoadBalancingV2 LoadBalancer complete"
    }
    spec {
        enableCapacityReservationProvisionStabilize = false
        enablePrefixForIpv6SourceNat = "example-enable-prefix-for-ipv6-source-nat"
        enforceSecurityGroupInboundRulesOnPrivateLinkTraffic = "example-enforce-security-group-inbound-rules-on-private-link-traffic"
        ipAddressType = "example-ip-address-type"
        ipv4IpamPoolId = "example-ipv4-ipam-pool-id"
        loadBalancerAttributes = [
            {
                key = "example-key",
                value = "example-value"
            }
        ]
        minimumLoadBalancerCapacity = {
            capacityUnits = 1
        }
        name = "example-name"
        scheme = "example-scheme"
        securityGroups = [
            "example-security-group"
        ]
        subnetMappings = [
            {
                allocationId = "example-allocation-id",
                iPv6Address = "example-i-pv6-address",
                privateIPv4Address = "example-private-i-pv4-address",
                sourceNatIpv6Prefix = "example-source-nat-ipv6-prefix",
                subnetId = "example-subnet-id"
            }
        ]
        subnets = [
            "example-subnet"
        ]
        tags = [
            {
                key = "example-key",
                value = "example-value"
            }
        ]
        type = "example-type"
    }
}
```

```yaml
version: "2025-11-02"
resources:
    loadBalancer:
        type: aws/elasticloadbalancingv2/loadBalancer
        metadata:
            displayName: AWS ElasticLoadBalancingV2 LoadBalancer complete
        spec:
            enableCapacityReservationProvisionStabilize: false
            enablePrefixForIpv6SourceNat: example-enable-prefix-for-ipv6-source-nat
            enforceSecurityGroupInboundRulesOnPrivateLinkTraffic: example-enforce-security-group-inbound-rules-on-private-link-traffic
            ipAddressType: example-ip-address-type
            ipv4IpamPoolId: example-ipv4-ipam-pool-id
            loadBalancerAttributes:
                - key: example-key
                  value: example-value
            minimumLoadBalancerCapacity:
                capacityUnits: 1
            name: example-name
            scheme: example-scheme
            securityGroups:
                - example-security-group
            subnetMappings:
                - allocationId: example-allocation-id
                  iPv6Address: example-i-pv6-address
                  privateIPv4Address: example-private-i-pv4-address
                  sourceNatIpv6Prefix: example-source-nat-ipv6-prefix
                  subnetId: example-subnet-id
            subnets:
                - example-subnet
            tags:
                - key: example-key
                  value: example-value
            type: example-type
```

```javascript
{
  "version": "2025-11-02",
  "resources": {
    "loadBalancer": {
      "type": "aws/elasticloadbalancingv2/loadBalancer",
      "metadata": {
        "displayName": "AWS ElasticLoadBalancingV2 LoadBalancer complete"
      },
      "spec": {
        "enableCapacityReservationProvisionStabilize": false,
        "enablePrefixForIpv6SourceNat": "example-enable-prefix-for-ipv6-source-nat",
        "enforceSecurityGroupInboundRulesOnPrivateLinkTraffic": "example-enforce-security-group-inbound-rules-on-private-link-traffic",
        "ipAddressType": "example-ip-address-type",
        "ipv4IpamPoolId": "example-ipv4-ipam-pool-id",
        "loadBalancerAttributes": [
          {
            "key": "example-key",
            "value": "example-value"
          }
        ],
        "minimumLoadBalancerCapacity": {
          "capacityUnits": 1
        },
        "name": "example-name",
        "scheme": "example-scheme",
        "securityGroups": [
          "example-security-group"
        ],
        "subnetMappings": [
          {
            "allocationId": "example-allocation-id",
            "iPv6Address": "example-i-pv6-address",
            "privateIPv4Address": "example-private-i-pv4-address",
            "sourceNatIpv6Prefix": "example-source-nat-ipv6-prefix",
            "subnetId": "example-subnet-id"
          }
        ],
        "subnets": [
          "example-subnet"
        ],
        "tags": [
          {
            "key": "example-key",
            "value": "example-value"
          }
        ],
        "type": "example-type"
      }
    }
  }
}
```
