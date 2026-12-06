package raff

import (
	"encoding/json"
	"testing"
)

// An update sends only the fields that are set, so a description change does
// not reset the port or turn previews off.
func TestUpdateAppServiceRequestSendsOnlySetFields(t *testing.T) {
	body, err := json.Marshal(&UpdateAppServiceRequest{Description: String("api"), PreviewsEnabled: Bool(false)})
	if err != nil {
		t.Fatal(err)
	}
	if got, want := string(body), `{"description":"api","previews_enabled":false}`; got != want {
		t.Errorf("body = %s, want %s", got, want)
	}
}

// A create carries the GitHub connection, the variables and the database link
// under the names the API reads.
func TestCreateAppServiceRequestNewFields(t *testing.T) {
	body, err := json.Marshal(&CreateAppServiceRequest{Name: "web", ServiceType: "web", SourceType: "git",
		GitHubInstallationID: "8d0c5f3e-1f1d-4b7a-8a59-0e1f7d6c2b3a", LinkDatabaseID: "a1b2c3d4",
		EnvVars: []AppEnvVarInput{{Key: "API_KEY", Value: "x", IsSecret: true}}})
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]any
	if err := json.Unmarshal(body, &got); err != nil {
		t.Fatal(err)
	}
	if got["github_installation_id"] != "8d0c5f3e-1f1d-4b7a-8a59-0e1f7d6c2b3a" || got["link_database_id"] != "a1b2c3d4" {
		t.Errorf("body = %s", body)
	}
	vars, ok := got["env_vars"].([]any)
	if !ok || len(vars) != 1 || vars[0].(map[string]any)["is_secret"] != true {
		t.Errorf("env_vars = %v", got["env_vars"])
	}
}

// An amount the key's role may not read is left out of the answer: it reads as
// nil, never as $0.00, and an amount that is sent keeps its value.
func TestAppUsageHiddenAmountsAreNil(t *testing.T) {
	var hidden AppUsage
	if err := json.Unmarshal([]byte(`{"services":[{"service_id":"s1","service_name":"web","project_id":"p1","tier_id":2,"replica_hours":3.5}],"period_start":"2026-12-01","period_end":"2026-12-31"}`), &hidden); err != nil {
		t.Fatal(err)
	}
	if hidden.TotalEstimatedCostUSD != nil || hidden.Services[0].EstimatedCostUSD != nil {
		t.Errorf("hidden amounts = %v, %v, want nil", hidden.TotalEstimatedCostUSD, hidden.Services[0].EstimatedCostUSD)
	}
	if hidden.Services[0].ProjectID != "p1" {
		t.Errorf("project_id = %q, want p1", hidden.Services[0].ProjectID)
	}
	var shown AppUsage
	if err := json.Unmarshal([]byte(`{"services":[{"service_id":"s1","estimated_cost_usd":0}],"total_estimated_cost_usd":4.2}`), &shown); err != nil {
		t.Fatal(err)
	}
	if shown.Services[0].EstimatedCostUSD == nil || *shown.Services[0].EstimatedCostUSD != 0 || shown.TotalEstimatedCostUSD == nil || *shown.TotalEstimatedCostUSD != 4.2 {
		t.Errorf("shown amounts = %v, %v", shown.Services[0].EstimatedCostUSD, shown.TotalEstimatedCostUSD)
	}
	var caps AppSpendSettings
	if err := json.Unmarshal([]byte(`{"enabled":true,"cap_action":"pause"}`), &caps); err != nil {
		t.Fatal(err)
	}
	if caps.MonthlyCapUSD != nil {
		t.Errorf("hidden cap = %v, want nil", *caps.MonthlyCapUSD)
	}
}
