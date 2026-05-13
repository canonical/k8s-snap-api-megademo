package api

// UpgradeCheckRPC is the path for the UpgradeCheck RPC.
const UpgradeCheckRPC = "k8sd/upgrade-check"

// UpgradeCheckRequest is the request message for the UpgradeCheck RPC.
type UpgradeCheckRequest struct {
	FromVersion string `json:"from-version" yaml:"from-version"`
	ToVersion   string `json:"to-version"   yaml:"to-version"`
}

// UpgradeCheckResponse is the response message for the UpgradeCheck RPC.
type UpgradeCheckResponse struct {
	FromVersion string                   `json:"from-version,omitempty" yaml:"from-version,omitempty"`
	ToVersion   string                   `json:"to-version,omitempty"   yaml:"to-version,omitempty"`
	Verdict     string                   `json:"verdict,omitempty"      yaml:"verdict,omitempty"`
	Components  []UpgradeComponentResult `json:"components,omitempty"   yaml:"components,omitempty"`
	Summary     string                   `json:"summary,omitempty"      yaml:"summary,omitempty"`
}
