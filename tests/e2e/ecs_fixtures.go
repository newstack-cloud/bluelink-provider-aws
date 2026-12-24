//go:build integration

package e2e

import (
	"context"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	ec2types "github.com/aws/aws-sdk-go-v2/service/ec2/types"
	"github.com/stretchr/testify/require"
)

const (
	// A security group can't be deleted while a network interface still uses it, and
	// the load balancer's and the tasks' interfaces are released some minutes after
	// both are destroyed.
	securityGroupDeleteDeadline = 10 * time.Minute
	securityGroupDeleteInterval = 15 * time.Second
)

// ContractSecurityGroups holds the IDs of the security groups the ECS contract
// blueprint takes as variables.
type ContractSecurityGroups struct {
	LoadBalancer string
	Service      string
}

// CreateContractSecurityGroups creates the ECS contract's two security groups in the
// region's default VPC (raw EC2 API), registering cleanup: the load balancer's, open
// on port 80, and the service's, open on port 80 to the load balancer's group only.
//
// They stand in for the groups the placement links will create once a flex VPC can
// adopt the default VPC (NEW-21) and place ECS services and load balancers in it.
// The provider has no security group resource, by design.
func (h *Harness) CreateContractSecurityGroups(t *testing.T) ContractSecurityGroups {
	t.Helper()
	enableECSSweep()
	client := ec2.NewFromConfig(h.AWSConfig)
	vpcID := h.defaultVPCID(t, client)

	loadBalancer := h.createSecurityGroup(t, client, vpcID, "app-lb",
		"HTTP from anywhere to the app's load balancer")
	authorizeIngress(t, h, client, loadBalancer, ec2types.IpPermission{
		IpProtocol: aws.String("tcp"),
		FromPort:   aws.Int32(80),
		ToPort:     aws.Int32(80),
		IpRanges:   []ec2types.IpRange{{CidrIp: aws.String("0.0.0.0/0")}},
	})

	service := h.createSecurityGroup(t, client, vpcID, "app-service",
		"The app's container port, from its load balancer only")
	fromLoadBalancer := ec2types.IpPermission{
		IpProtocol:       aws.String("tcp"),
		FromPort:         aws.Int32(80),
		ToPort:           aws.Int32(80),
		UserIdGroupPairs: []ec2types.UserIdGroupPair{{GroupId: aws.String(loadBalancer)}},
	}
	authorizeIngress(t, h, client, service, fromLoadBalancer)

	// Runs before the service group's own delete. The rule references the load
	// balancer's group, so while it exists that group can't be deleted either, even if
	// the service group outlives its delete deadline.
	t.Cleanup(func() {
		_, err := client.RevokeSecurityGroupIngress(h.Ctx, &ec2.RevokeSecurityGroupIngressInput{
			GroupId:       aws.String(service),
			IpPermissions: []ec2types.IpPermission{fromLoadBalancer},
		})
		code := apiErrorCode(err)
		if code != "" && code != "InvalidGroup.NotFound" && code != "InvalidPermission.NotFound" {
			t.Errorf("revoke ingress on security group %s: %v", service, err)
		}
	})

	return ContractSecurityGroups{LoadBalancer: loadBalancer, Service: service}
}

func (h *Harness) defaultVPCID(t *testing.T, client *ec2.Client) string {
	t.Helper()
	out, err := client.DescribeVpcs(h.Ctx, &ec2.DescribeVpcsInput{
		Filters: []ec2types.Filter{{Name: aws.String("is-default"), Values: []string{"true"}}},
	})
	require.NoError(t, err, "describe the default VPC")
	require.NotEmptyf(t, out.Vpcs, "no default VPC in %s", h.Region)
	return aws.ToString(out.Vpcs[0].VpcId)
}

// Each group's cleanup is registered as soon as it exists, so a later failure still
// removes it. Cleanups run last-registered first, after the deployed instance's
// destroy, since the groups are created before the blueprint is deployed.
func (h *Harness) createSecurityGroup(
	t *testing.T,
	client *ec2.Client,
	vpcID string,
	label string,
	description string,
) string {
	t.Helper()
	out, err := client.CreateSecurityGroup(h.Ctx, &ec2.CreateSecurityGroupInput{
		GroupName:   aws.String(h.Name(label)),
		Description: aws.String(description),
		VpcId:       aws.String(vpcID),
	})
	require.NoErrorf(t, err, "create the %s security group", label)
	groupID := aws.ToString(out.GroupId)

	t.Cleanup(func() {
		if err := h.deleteSecurityGroup(client, groupID); err != nil {
			t.Errorf("delete security group %s (%s): %v", groupID, label, err)
		}
	})
	return groupID
}

func authorizeIngress(
	t *testing.T,
	h *Harness,
	client *ec2.Client,
	groupID string,
	permission ec2types.IpPermission,
) {
	t.Helper()
	_, err := client.AuthorizeSecurityGroupIngress(h.Ctx, &ec2.AuthorizeSecurityGroupIngressInput{
		GroupId:       aws.String(groupID),
		IpPermissions: []ec2types.IpPermission{permission},
	})
	require.NoErrorf(t, err, "authorize ingress on %s", groupID)
}

// Retries while network interfaces still hold the group, and treats a group that's
// already gone as deleted.
//
// The deadline bounds each request as well as the retries, so a stalled call can't
// hold the cleanup past it.
func (h *Harness) deleteSecurityGroup(client *ec2.Client, groupID string) error {
	ctx, cancel := context.WithTimeout(h.Ctx, securityGroupDeleteDeadline)
	defer cancel()
	for {
		_, err := client.DeleteSecurityGroup(ctx, &ec2.DeleteSecurityGroupInput{
			GroupId: aws.String(groupID),
		})
		switch apiErrorCode(err) {
		case "":
			return nil
		case "InvalidGroup.NotFound":
			return nil
		case "DependencyViolation":
			if waitErr := sleepOrDone(ctx, securityGroupDeleteInterval); waitErr != nil {
				return err
			}
		default:
			return err
		}
	}
}
