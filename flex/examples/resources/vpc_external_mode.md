**YAML**

```yaml
resources:
    platformVPC:
        type: aws/flex/vpc
        linkSelector:
            byLabel:
                network: platformVPC
        spec:
            # A label for what Bluelink creates inside the VPC. It is not used to
            # locate the VPC, which is identified by externalNetwork.vpcId.
            name: ordersApp
            mode: external
            externalNetwork:
                vpcId: vpc-0abc123def4567890
                subnets:
                    private:
                        ids:
                            - subnet-0aaa111
                            - subnet-0bbb222
                        # Declared rather than discovered. A NAT gateway in a route
                        # table is necessary and not sufficient, and centralised egress
                        # over a transit gateway presents as a plain route to it.
                        egress: internet
                    public:
                        ids:
                            - subnet-0ccc333
                        egress: none
            # The only thing created in a VPC Bluelink does not own: one empty group per
            # name, for a resource in the VPC that needs an identity of its own. A
            # database references it through securityGroupIdsByName, and the link
            # between a workload and that database opens the path between the two.
            securityGroups:
                - ordersDatabase
```
