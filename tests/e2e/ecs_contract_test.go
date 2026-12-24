//go:build integration

package e2e

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/newstack-cloud/bluelink/libs/blueprint/core"
	"github.com/stretchr/testify/require"
)

const (
	// The deploy returns once the service is stable, but its target may still be on
	// its first health checks, and the load balancer's DNS name can take a minute or
	// two to resolve after it's created.
	loadBalancerReachableDeadline = 5 * time.Minute
	loadBalancerReachableInterval = 10 * time.Second
	loadBalancerRequestTimeout    = 10 * time.Second
)

// TestECSContract deploys the ECS contract blueprint, the smallest app an ECS
// target emits: one HTTP service on Fargate behind a load balancer in the default
// VPC, with access to one SQS queue. It checks that the service answers through its
// load balancer, and that the task role grants the queue access the app consumes
// with.
//
// It creates a load balancer and takes around 10 to 15 minutes, so it runs only
// with E2E_SLOW set.
func TestECSContract(t *testing.T) {
	requireSlowE2E(t)
	t.Parallel()

	h := Setup(t)
	groups := h.CreateContractSecurityGroups(t)
	inst := h.Deploy(t, "ecs_contract.blueprint", map[string]*core.ScalarValue{
		"region":                      core.ScalarFromString(h.Region),
		"loadBalancerSecurityGroupId": core.ScalarFromString(groups.LoadBalancer),
		"serviceSecurityGroupId":      core.ScalarFromString(groups.Service),
	})

	dnsName := core.StringValue(inst.Export(t, "loadBalancerDnsName"))
	require.NotEmpty(t, dnsName, "expected the load balancer's DNS name")
	requireHTTPOK(t, h.Ctx, "http://"+dnsName+"/")

	queueARN := fmt.Sprintf("arn:aws:sqs:%s:%s:%s-app-queue", h.Region, h.Account.AccountID, h.NamePrefix)
	policy, ok := h.RoleNamedInlinePolicy(t, h.NamePrefix+"-app-task-role", h.NamePrefix+"-app-queue-access")
	require.True(t, ok, "expected the task role's queue access policy")
	requireAllowStatement(t, policy, queueARN, []string{
		"sqs:ReceiveMessage",
		"sqs:DeleteMessage",
		"sqs:ChangeMessageVisibility",
		"sqs:GetQueueAttributes",
	})
}

// An IAM policy's Action and Resource can each be a string or a list.
type stringOrList []string

func (s *stringOrList) UnmarshalJSON(data []byte) error {
	var single string
	if err := json.Unmarshal(data, &single); err == nil {
		*s = []string{single}
		return nil
	}
	return json.Unmarshal(data, (*[]string)(s))
}

// requireAllowStatement fails unless one Allow statement in the policy grants every
// action on the resource.
func requireAllowStatement(t *testing.T, policyJSON, resource string, actions []string) {
	t.Helper()
	var policy struct {
		Statement []struct {
			Effect   string       `json:"Effect"`
			Action   stringOrList `json:"Action"`
			Resource stringOrList `json:"Resource"`
		} `json:"Statement"`
	}
	require.NoError(t, json.Unmarshal([]byte(policyJSON), &policy), "decode the policy")

	for _, statement := range policy.Statement {
		if statement.Effect == "Allow" &&
			slices.Contains(statement.Resource, resource) &&
			containsAll(statement.Action, actions) {
			return
		}
	}
	t.Fatalf("no Allow statement grants %v on %s in %s", actions, resource, policyJSON)
}

func containsAll(have, want []string) bool {
	for _, item := range want {
		if !slices.Contains(have, item) {
			return false
		}
	}
	return true
}

// requireHTTPOK retries a GET until it returns 200, failing with the last status or
// error once the deadline passes.
func requireHTTPOK(t *testing.T, ctx context.Context, url string) {
	t.Helper()
	client := &http.Client{Timeout: loadBalancerRequestTimeout}
	deadline := time.Now().Add(loadBalancerReachableDeadline)

	var last string
	for {
		status, err := getStatus(ctx, client, url)
		if err == nil && status == http.StatusOK {
			return
		}
		if err != nil {
			last = err.Error()
		} else {
			last = fmt.Sprintf("status %d", status)
		}

		if time.Now().After(deadline) {
			require.FailNowf(t, "load balancer not reachable",
				"%s did not return 200 within %s: %s", url, loadBalancerReachableDeadline, last)
		}
		time.Sleep(loadBalancerReachableInterval)
	}
}

func getStatus(ctx context.Context, client *http.Client, url string) (int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return 0, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return 0, err
	}
	// Only the status matters, and a body that fails to close changes nothing here.
	_ = resp.Body.Close()
	return resp.StatusCode, nil
}
