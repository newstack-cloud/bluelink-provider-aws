//go:build integration

package e2e

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/cloudcontrol"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	ec2types "github.com/aws/aws-sdk-go-v2/service/ec2/types"
	"github.com/aws/aws-sdk-go-v2/service/resourcegroupstaggingapi"
	taggingtypes "github.com/aws/aws-sdk-go-v2/service/resourcegroupstaggingapi/types"
	"github.com/aws/smithy-go"
)

// The sweep for what the ECS contract deploys: an ECS service, cluster and task
// definition, a load balancer and target group, a log group, and the two security
// groups its test creates in the default VPC.

// A deleted cluster can stay listed for a while as inactive, so each match is
// confirmed before it counts as a leak.
func (c *sweepClients) leakedECSClusters(ctx context.Context, scopes []string) []leakedResource {
	leaks := []leakedResource{}
	for _, leak := range c.leakedCloudControlResources(ctx, scopes, "AWS::ECS::Cluster", kindECSCluster) {
		if c.cloudControlResourceExists(ctx, "AWS::ECS::Cluster", leak.id) {
			leaks = append(leaks, leak)
		}
	}

	return leaks
}

// A service can only be listed within its cluster, so this lists the services in
// each cluster in scope. Each identifier ("<service ARN>|<cluster>", with the ARN
// ending "service/<cluster>/<name>") is still checked against the cluster, so a list
// that ignored the cluster filter couldn't reach anyone else's services.
func (c *sweepClients) leakedECSServices(ctx context.Context, scopes []string) []leakedResource {
	clusters, err := c.listCloudControlIdentifiers(ctx, "AWS::ECS::Cluster", nil)
	if err != nil {
		c.discoveryFailed("list AWS::ECS::Cluster", err)
	}

	leaks := []leakedResource{}
	for _, cluster := range clusters {
		if !nameInScopes(cluster, scopes) {
			continue
		}
		model, err := json.Marshal(map[string]string{"Cluster": cluster})
		if err != nil {
			c.discoveryFailed("encode the service list model for "+cluster, err)
			continue
		}
		services, err := c.listCloudControlIdentifiers(ctx, "AWS::ECS::Service", aws.String(string(model)))
		if err != nil {
			c.discoveryFailed("list AWS::ECS::Service in "+cluster, err)
		}
		for _, service := range services {
			if strings.Contains(service, "service/"+cluster+"/") {
				leaks = append(leaks, newLeak(kindECSService, service))
			}
		}
	}

	return leaks
}

// A task definition's identifier is its ARN, ending in "task-definition/<family>:<revision>".
// Its family carries the scope. Cloud Control lists only active revisions, so the ones
// the teardown deregistered don't show up.
func (c *sweepClients) leakedECSTaskDefinitions(ctx context.Context, scopes []string) []leakedResource {
	arns, err := c.listCloudControlIdentifiers(ctx, "AWS::ECS::TaskDefinition", nil)
	if err != nil {
		c.discoveryFailed("list AWS::ECS::TaskDefinition", err)
	}

	leaks := []leakedResource{}
	for _, arn := range arns {
		_, familyAndRevision, found := strings.Cut(arn, "task-definition/")
		if found && nameInScopes(familyAndRevision, scopes) {
			leaks = append(leaks, newLeak(kindECSTaskDefinition, arn))
		}
	}

	return leaks
}

// Only ECS log groups ("/ecs/<prefix>-app"). Lambda's own log groups also carry the
// scope, and teardown doesn't delete those, so matching them would report a leak on
// every run that invokes a function.
func (c *sweepClients) leakedLogGroups(ctx context.Context, scopes []string) []leakedResource {
	names, err := c.listCloudControlIdentifiers(ctx, "AWS::Logs::LogGroup", nil)
	if err != nil {
		c.discoveryFailed("list AWS::Logs::LogGroup", err)
	}

	leaks := []leakedResource{}
	for _, name := range names {
		path, isECS := strings.CutPrefix(name, "/ecs/")
		if isECS && nameInScopes(path, scopes) {
			leaks = append(leaks, newLeak(kindLogGroup, name))
		}
	}

	return leaks
}

func (c *sweepClients) leakedLoadBalancers(ctx context.Context, scopes []string) []leakedResource {
	return c.leakedByNameTag(
		ctx, scopes, "elasticloadbalancing:loadbalancer",
		"AWS::ElasticLoadBalancingV2::LoadBalancer", kindLoadBalancer,
	)
}

func (c *sweepClients) leakedTargetGroups(ctx context.Context, scopes []string) []leakedResource {
	return c.leakedByNameTag(
		ctx, scopes, "elasticloadbalancing:targetgroup",
		"AWS::ElasticLoadBalancingV2::TargetGroup", kindTargetGroup,
	)
}

// AWS generates load balancer and target group names, so these are found by the Name
// tag the blueprint gives them. The tagging API can go on returning a resource for a
// while after it's deleted, so each match is confirmed through Cloud Control before
// it counts as a leak.
func (c *sweepClients) leakedByNameTag(
	ctx context.Context,
	scopes []string,
	resourceType string,
	ccTypeName string,
	kind string,
) []leakedResource {
	leaks := []leakedResource{}
	paginator := resourcegroupstaggingapi.NewGetResourcesPaginator(
		c.tagging,
		&resourcegroupstaggingapi.GetResourcesInput{
			ResourceTypeFilters: []string{resourceType},
		},
	)
	for paginator.HasMorePages() {
		page, err := paginator.NextPage(ctx)
		if err != nil {
			c.discoveryFailed("list "+resourceType+" by tag", err)
			return leaks
		}
		for _, mapping := range page.ResourceTagMappingList {
			arn := aws.ToString(mapping.ResourceARN)
			if !nameTagInScopes(mapping.Tags, scopes) || !c.cloudControlResourceExists(ctx, ccTypeName, arn) {
				continue
			}
			leaks = append(leaks, newLeak(kind, arn))
		}
	}

	return leaks
}

func nameTagInScopes(tags []taggingtypes.Tag, scopes []string) bool {
	for _, tag := range tags {
		if aws.ToString(tag.Key) == "Name" && nameInScopes(aws.ToString(tag.Value), scopes) {
			return true
		}
	}

	return false
}

func (c *sweepClients) cloudControlResourceExists(ctx context.Context, typeName, identifier string) bool {
	_, err := c.cloudcontrol.GetResource(ctx, &cloudcontrol.GetResourceInput{
		TypeName:   aws.String(typeName),
		Identifier: aws.String(identifier),
	})
	if err == nil {
		return true
	}
	if !alreadyGone(err) {
		// Counted as present, so the delete gets a chance and reports a real failure.
		sweepWarn("get "+typeName+" "+identifier, err)
		return true
	}

	return false
}

// Only groups in the default VPC: a flex VPC's groups also carry the run's prefix,
// and the flex VPC kind removes them with their VPC.
func (c *sweepClients) leakedDefaultVPCSecurityGroups(
	ctx context.Context,
	scopes []string,
) []leakedResource {
	vpcs, err := c.ec2.DescribeVpcs(ctx, &ec2.DescribeVpcsInput{
		Filters: []ec2types.Filter{{Name: aws.String("is-default"), Values: []string{"true"}}},
	})
	if err != nil {
		c.discoveryFailed("describe the default VPC", err)
		return nil
	}
	if len(vpcs.Vpcs) == 0 {
		return nil
	}

	patterns := make([]string, len(scopes))
	for i, scope := range scopes {
		patterns[i] = scope + "*"
	}
	groups, err := c.ec2.DescribeSecurityGroups(ctx, &ec2.DescribeSecurityGroupsInput{
		Filters: []ec2types.Filter{
			{Name: aws.String("vpc-id"), Values: []string{aws.ToString(vpcs.Vpcs[0].VpcId)}},
			{Name: aws.String("group-name"), Values: patterns},
		},
	})
	if err != nil {
		c.discoveryFailed("describe security groups in the default VPC", err)
		return nil
	}

	// A group's ingress rules are their own kind, ordered before every group, because
	// one group's rule can reference another: the service's group admits the load
	// balancer's. With all the rules gone first, the groups delete in any order.
	leaks := []leakedResource{}
	for _, group := range groups.SecurityGroups {
		if len(group.IpPermissions) > 0 {
			leaks = append(leaks, leakedResource{
				kind:   kindDefaultVPCSecurityGroupRules,
				id:     aws.ToString(group.GroupName),
				handle: aws.ToString(group.GroupId),
			})
		}
		leaks = append(leaks, leakedResource{
			kind:   kindDefaultVPCSecurityGroup,
			id:     aws.ToString(group.GroupName),
			handle: aws.ToString(group.GroupId),
		})
	}

	return leaks
}

// Every group's ingress rules have been revoked by now (their kind comes first), so
// only network interfaces can still hold a group, and the delete retries while they do.
func (c *sweepClients) deleteDefaultVPCSecurityGroup(ctx context.Context, groupID string) error {
	deadline := time.Now().Add(leakSweepENIDeadline)
	for {
		_, err := c.ec2.DeleteSecurityGroup(ctx, &ec2.DeleteSecurityGroupInput{
			GroupId: aws.String(groupID),
		})
		if apiErrorCode(err) != "DependencyViolation" || time.Now().After(deadline) {
			return err
		}
		if err := sleepOrDone(ctx, leakSweepENIInterval); err != nil {
			return fmt.Errorf("still in use when the sweep budget ran out: %w", err)
		}
	}
}

func (c *sweepClients) revokeIngressRules(ctx context.Context, groupID string) error {
	rules, err := c.ec2.DescribeSecurityGroupRules(ctx, &ec2.DescribeSecurityGroupRulesInput{
		Filters: []ec2types.Filter{{Name: aws.String("group-id"), Values: []string{groupID}}},
	})
	if err != nil {
		return err
	}

	ingress := []string{}
	for _, rule := range rules.SecurityGroupRules {
		if !aws.ToBool(rule.IsEgress) {
			ingress = append(ingress, aws.ToString(rule.SecurityGroupRuleId))
		}
	}
	if len(ingress) == 0 {
		return nil
	}

	_, err = c.ec2.RevokeSecurityGroupIngress(ctx, &ec2.RevokeSecurityGroupIngressInput{
		GroupId:              aws.String(groupID),
		SecurityGroupRuleIds: ingress,
	})
	return err
}

func apiErrorCode(err error) string {
	if err == nil {
		return ""
	}
	var apiErr smithy.APIError
	if errors.As(err, &apiErr) {
		return apiErr.ErrorCode()
	}
	return "unknown"
}
