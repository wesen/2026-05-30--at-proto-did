package permissions

import (
	"testing"
)

func TestExplainScopeRepo(t *testing.T) {
	result, err := ExplainScope("repo:app.bsky.feed.post")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Resource != "repo" {
		t.Errorf("expected resource 'repo', got %s", result.Resource)
	}
	if result.Parameters["collection"].Value != "app.bsky.feed.post" {
		t.Errorf("expected collection 'app.bsky.feed.post', got %s", result.Parameters["collection"].Value)
	}
	if result.RiskLevel == "" {
		t.Error("expected non-empty risk level")
	}
}

func TestExplainScopeRepoWithActions(t *testing.T) {
	result, err := ExplainScope("repo:app.bsky.feed.post?action=create&action=delete")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	actions, ok := result.Parameters["action"]
	if !ok {
		t.Fatal("expected 'action' parameter")
	}
	if len(actions.Values) != 2 {
		t.Errorf("expected 2 action values, got %d", len(actions.Values))
	}
	if actions.Values[0] != "create" || actions.Values[1] != "delete" {
		t.Errorf("expected [create, delete], got %v", actions.Values)
	}
}

func TestExplainScopeRepoWildcard(t *testing.T) {
	result, err := ExplainScope("repo:*")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Parameters["collection"].IsWildcard {
		t.Error("expected wildcard collection")
	}
	if result.RiskLevel != "high" {
		t.Errorf("expected risk level 'high' for wildcard, got %s", result.RiskLevel)
	}
}

func TestExplainScopeIdentity(t *testing.T) {
	result, err := ExplainScope("identity:handle")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Resource != "identity" {
		t.Errorf("expected resource 'identity', got %s", result.Resource)
	}
	if result.Parameters["attr"].Value != "handle" {
		t.Errorf("expected attr 'handle', got %s", result.Parameters["attr"].Value)
	}
}

func TestExplainScopeIdentityWildcard(t *testing.T) {
	result, err := ExplainScope("identity:*")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.RiskLevel != "critical" {
		t.Errorf("expected risk level 'critical' for identity:*, got %s", result.RiskLevel)
	}
}

func TestExplainScopeBlob(t *testing.T) {
	result, err := ExplainScope("blob:*/*")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Resource != "blob" {
		t.Errorf("expected resource 'blob', got %s", result.Resource)
	}
}

func TestExplainScopeRPC(t *testing.T) {
	result, err := ExplainScope("rpc:app.bsky.feed.getFeed?aud=*")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Resource != "rpc" {
		t.Errorf("expected resource 'rpc', got %s", result.Resource)
	}
	if result.Parameters["lxm"].Value != "app.bsky.feed.getFeed" {
		t.Errorf("expected lxm 'app.bsky.feed.getFeed', got %s", result.Parameters["lxm"].Value)
	}
}

func TestExplainScopeAccount(t *testing.T) {
	result, err := ExplainScope("account:email")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Resource != "account" {
		t.Errorf("expected resource 'account', got %s", result.Resource)
	}
}

func TestExplainScopeAccountManage(t *testing.T) {
	result, err := ExplainScope("account:repo?action=manage")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.RiskLevel != "critical" {
		t.Errorf("expected risk level 'critical' for account:repo manage, got %s", result.RiskLevel)
	}
}

func TestExplainScopeInclude(t *testing.T) {
	result, err := ExplainScope("include:com.atproto.authBasic?aud=did:web:api.bsky.app%23bsky_appview")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Resource != "include" {
		t.Errorf("expected resource 'include', got %s", result.Resource)
	}
}

func TestExplainScopeUnknown(t *testing.T) {
	_, err := ExplainScope("unknown:value")
	if err == nil {
		t.Error("expected error for unknown resource type")
	}
}
