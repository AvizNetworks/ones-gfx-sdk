package ones

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"reflect"
	"testing"
)

const policyRefBody = `{"status":"success","message":"done","data":{"policyName":"a-to-b"}}`

var (
	policySource = NetworkPolicySide{Type: NetworkPolicyTypeTenant, TenantName: "tenant-a"}
	policyDest   = NetworkPolicySide{Type: NetworkPolicyTypeService, TenantName: "tenant-b", ServiceName: "db", Endpoints: []string{"10.20.1.21"}}
)

// spec returns the "spec" object of a recorded create or patch body.
func spec(t *testing.T, r stubRequest) map[string]interface{} {
	t.Helper()
	s, ok := r.Body["spec"].(map[string]interface{})
	if !ok {
		t.Fatalf("body has no spec: %v", r.Body)
	}
	return s
}

func TestCreateNetworkPolicyWithRules(t *testing.T) {
	stub, c := newFMStub(t, map[string]stubResponse{"POST /fabrics/F/networkpolicy": ok(policyRefBody)})

	ref, err := CreateNetworkPolicyWith(context.Background(), c, NetworkPolicyRequest{
		FabricName: "F", PolicyName: "a-to-b", Source: policySource, Destination: policyDest,
		Rules: []NetworkPolicyRule{
			{Protocol: NetworkPolicyProtocolTCP, Port: "5432"},
			{Protocol: NetworkPolicyProtocolUDP, Port: "8000-8100", SourcePort: "53", Action: NetworkPolicyActionDeny},
			{Protocol: NetworkPolicyProtocolICMP},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if ref.PolicyName != "a-to-b" {
		t.Errorf("ref = %+v", ref)
	}
	r := stub.last()
	if r.Method != http.MethodPost || r.Path != "/fabrics/F/networkpolicy" {
		t.Errorf("request = %s %s", r.Method, r.Path)
	}
	want := map[string]interface{}{"rules": []interface{}{
		map[string]interface{}{"protocol": "tcp", "port": "5432"},
		map[string]interface{}{"protocol": "udp", "port": "8000-8100", "sourcePort": "53", "action": "deny"},
		map[string]interface{}{"protocol": "icmp"},
	}}
	if got := spec(t, r)["traffic"]; !reflect.DeepEqual(got, want) {
		t.Errorf("spec.traffic = %v, want %v", got, want)
	}
}

// Without rules the body carries no traffic block: FM rejects one with no
// rules, and the positional calls must send what they sent before.
func TestNetworkPolicyWithoutRulesSendsNoTraffic(t *testing.T) {
	stub, c := newFMStub(t, map[string]stubResponse{
		"POST /fabrics/F/networkpolicy":         ok(policyRefBody),
		"PATCH /fabrics/F/networkpolicy/a-to-b": ok(policyRefBody),
	})
	ctx := context.Background()

	calls := map[string]func() error{
		"CreateNetworkPolicy": func() error {
			_, err := CreateNetworkPolicy(ctx, c, "F", "a-to-b", policySource, policyDest)
			return err
		},
		"CreateNetworkPolicyWith": func() error {
			_, err := CreateNetworkPolicyWith(ctx, c, NetworkPolicyRequest{FabricName: "F", PolicyName: "a-to-b", Source: policySource, Destination: policyDest, Rules: []NetworkPolicyRule{}})
			return err
		},
		"PatchNetworkPolicy": func() error {
			_, err := PatchNetworkPolicy(ctx, c, "F", "a-to-b", policySource, policyDest)
			return err
		},
	}
	for name, call := range calls {
		if err := call(); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if _, has := spec(t, stub.last())["traffic"]; has {
			t.Errorf("%s sent a traffic block: %v", name, stub.last().Body)
		}
	}
}

func TestPatchNetworkPolicyWithRules(t *testing.T) {
	stub, c := newFMStub(t, map[string]stubResponse{"PATCH /fabrics/F/networkpolicy/a-to-b": ok(policyRefBody)})

	_, err := PatchNetworkPolicyWith(context.Background(), c, NetworkPolicyRequest{
		FabricName: "F", PolicyName: "a-to-b", Source: policySource, Destination: policyDest,
		Rules: []NetworkPolicyRule{{Protocol: NetworkPolicyProtocolTCP, Port: "443"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	r := stub.last()
	if r.Method != http.MethodPatch || r.Path != "/fabrics/F/networkpolicy/a-to-b" {
		t.Errorf("request = %s %s", r.Method, r.Path)
	}
	if name := r.Body["policy"].(map[string]interface{})["name"]; name != "a-to-b" {
		t.Errorf("policy.name = %v", name)
	}
	want := map[string]interface{}{"rules": []interface{}{map[string]interface{}{"protocol": "tcp", "port": "443"}}}
	if got := spec(t, r)["traffic"]; !reflect.DeepEqual(got, want) {
		t.Errorf("spec.traffic = %v, want %v", got, want)
	}
}

func TestNetworkPolicyWithValidatesBeforeSending(t *testing.T) {
	stub, c := newFMStub(t, nil)
	ctx := context.Background()

	long := NetworkPolicyRequest{FabricName: "F", PolicyName: "this-name-is-longer-than-24"}
	var ve *ValidationError
	if err := long.Validate(); !errors.As(err, &ve) || ve.Field != "policyName" {
		t.Errorf("Validate = %v, want a policyName ValidationError", err)
	}
	if _, err := CreateNetworkPolicyWith(ctx, c, long); err == nil {
		t.Error("CreateNetworkPolicyWith accepted a name over the limit")
	}
	if _, err := PatchNetworkPolicyWith(ctx, c, NetworkPolicyRequest{FabricName: "F"}); err == nil {
		t.Error("PatchNetworkPolicyWith accepted an empty policy name")
	}
	if n := len(stub.all()); n != 0 {
		t.Errorf("%d requests sent", n)
	}
}

// FM answers a single port as a number and a range as a string.
func TestListNetworkPoliciesDecodesRules(t *testing.T) {
	_, c := newFMStub(t, map[string]stubResponse{"GET /fabrics/F/networkpolicy": ok(`{"status":"success","fabricName":"F","count":2,"policies":[
		{"policy":{"name":"a-to-b"},"spec":{"source":{"type":"tenant","tenantName":"tenant-a"},"destination":{"type":"tenant","tenantName":"tenant-b"},
		 "traffic":{"rules":[{"protocol":"tcp","port":443,"action":"allow"},{"protocol":"udp","port":"8000-8100","sourcePort":53,"action":"deny"},{"protocol":"icmp","action":"allow"}]}}},
		{"policy":{"name":"c-to-d"},"spec":{"source":{"type":"tenant","tenantName":"tenant-c"},"destination":{"type":"tenant","tenantName":"tenant-d"}}}]}`)})

	list, err := ListNetworkPolicies(context.Background(), c, "F")
	if err != nil {
		t.Fatal(err)
	}
	if len(list.Policies) != 2 {
		t.Fatalf("policies = %+v", list.Policies)
	}
	if tr := list.Policies[0].Spec.Traffic; tr == nil || !reflect.DeepEqual(tr.Rules, []NetworkPolicyRule{
		{Protocol: "tcp", Port: "443", Action: "allow"},
		{Protocol: "udp", Port: "8000-8100", SourcePort: "53", Action: "deny"},
		{Protocol: "icmp", Action: "allow"},
	}) {
		t.Errorf("rules = %+v", tr)
	}
	if tr := list.Policies[1].Spec.Traffic; tr != nil {
		t.Errorf("policy without rules decoded traffic %+v", tr)
	}
}

func TestNetworkPolicyPortJSON(t *testing.T) {
	for in, want := range map[string]NetworkPolicyPort{`443`: "443", `"443"`: "443", `"8000-8100"`: "8000-8100", `null`: ""} {
		var p NetworkPolicyPort
		if err := json.Unmarshal([]byte(in), &p); err != nil || p != want {
			t.Errorf("Unmarshal(%s) = %q, %v; want %q", in, p, err, want)
		}
	}
	out, _ := json.Marshal(NetworkPolicyRule{Protocol: "tcp", Port: "443"})
	if string(out) != `{"protocol":"tcp","port":"443"}` {
		t.Errorf("Marshal = %s", out)
	}
}

func TestDeleteNetworkPolicy(t *testing.T) {
	stub, c := newFMStub(t, map[string]stubResponse{"DELETE /fabrics/F/networkpolicy/a-to-b": ok(policyRefBody)})

	ref, err := DeleteNetworkPolicy(context.Background(), c, "F", "a-to-b")
	if err != nil {
		t.Fatal(err)
	}
	if ref == nil || ref.PolicyName != "a-to-b" {
		t.Errorf("ref = %+v", ref)
	}
	reqs := stub.all()
	if len(reqs) != 1 {
		t.Fatalf("%d requests sent, want 1", len(reqs))
	}
	if r := reqs[0]; r.Method != http.MethodDelete || r.Path != "/fabrics/F/networkpolicy/a-to-b" || r.Body != nil {
		t.Errorf("request = %s %s, body %v", r.Method, r.Path, r.Body)
	}
}

// A caller cleaning up must be able to tell "already gone" (404) from a
// failed delete.
func TestDeleteNetworkPolicyErrors(t *testing.T) {
	cases := []struct {
		name   string
		status int
		code   string
		check  func(error) bool
	}{
		{"policy not found", http.StatusNotFound, "NETWORK_POLICY_NOT_FOUND",
			func(err error) bool { var e *NotFoundError; return errors.As(err, &e) }},
		{"fabric not found", http.StatusNotFound, "FABRIC_NOT_FOUND",
			func(err error) bool { var e *NotFoundError; return errors.As(err, &e) }},
		{"server error", http.StatusInternalServerError, "",
			func(err error) bool { var e *ServerError; return errors.As(err, &e) }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			body := `{"status":"error","message":"delete failed"}`
			if tc.code != "" {
				body = `{"status":"error","message":"delete failed","error":{"code":"` + tc.code + `"}}`
			}
			_, c := newFMStub(t, map[string]stubResponse{"DELETE /fabrics/F/networkpolicy/a-to-b": {tc.status, body}})

			ref, err := DeleteNetworkPolicy(context.Background(), c, "F", "a-to-b")
			if err == nil || ref != nil {
				t.Fatalf("got %+v, %v; want an error", ref, err)
			}
			if !tc.check(err) {
				t.Errorf("error %T (%v) has the wrong type", err, err)
			}
			if apiErr := apiErrorOf(err); apiErr == nil || apiErr.StatusCode != tc.status {
				t.Errorf("APIError = %+v, want status %d", apiErr, tc.status)
			}
		})
	}
}

func TestDeleteNetworkPolicyValidatesBeforeSending(t *testing.T) {
	stub, c := newFMStub(t, nil)
	ctx := context.Background()

	for _, tc := range []struct{ fabric, policy, field string }{
		{"", "a-to-b", "fabricName"},
		{"F", "", "policyName"},
		{"F", "a/b", "policyName"},
	} {
		var ve *ValidationError
		if _, err := DeleteNetworkPolicy(ctx, c, tc.fabric, tc.policy); !errors.As(err, &ve) || ve.Field != tc.field {
			t.Errorf("DeleteNetworkPolicy(%q, %q) = %v, want a %s ValidationError", tc.fabric, tc.policy, err, tc.field)
		}
	}
	if _, err := DeleteNetworkPolicy(ctx, nil, "F", "a-to-b"); !errors.Is(err, ErrNilClient) {
		t.Errorf("nil client: %v", err)
	}
	if n := len(stub.all()); n != 0 {
		t.Errorf("%d requests sent", n)
	}
}

// Cleanup: the name create returns is the one delete removes, rules included.
func TestNetworkPolicyCreateThenDelete(t *testing.T) {
	stub, c := newFMStub(t, map[string]stubResponse{
		"POST /fabrics/F/networkpolicy":          ok(policyRefBody),
		"DELETE /fabrics/F/networkpolicy/a-to-b": ok(policyRefBody),
	})
	ctx := context.Background()

	ref, err := CreateNetworkPolicyWith(ctx, c, NetworkPolicyRequest{
		FabricName: "F", PolicyName: "a-to-b", Source: policySource, Destination: policyDest,
		Rules: []NetworkPolicyRule{{Protocol: NetworkPolicyProtocolTCP, Port: "443"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := DeleteNetworkPolicy(ctx, c, "F", ref.PolicyName); err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, r := range stub.all() {
		got = append(got, r.Method+" "+r.Path)
	}
	if want := []string{"POST /fabrics/F/networkpolicy", "DELETE /fabrics/F/networkpolicy/a-to-b"}; !reflect.DeepEqual(got, want) {
		t.Errorf("requests = %v, want %v", got, want)
	}
}
