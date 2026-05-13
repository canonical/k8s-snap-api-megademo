package api

// UpgradeWarning represents a single warning discovered during an upgrade check.
type UpgradeWarning struct {
	Severity  string `json:"severity,omitempty"  yaml:"severity,omitempty"`
	Component string `json:"component,omitempty" yaml:"component,omitempty"`
	Message   string `json:"message,omitempty"   yaml:"message,omitempty"`
}

// UpgradeComponentResult holds the result of checking a single component for upgrade compatibility.
type UpgradeComponentResult struct {
	Name         string           `json:"name,omitempty"         yaml:"name,omitempty"`
	FromVersion  string           `json:"from-version,omitempty"  yaml:"from-version,omitempty"`
	ToVersion    string           `json:"to-version,omitempty"    yaml:"to-version,omitempty"`
	RepoURL      string           `json:"repo-url,omitempty"      yaml:"repo-url,omitempty"`
	Verdict      string           `json:"verdict,omitempty"       yaml:"verdict,omitempty"`
	Warnings     []UpgradeWarning `json:"warnings,omitempty"      yaml:"warnings,omitempty"`
	Remediations []string         `json:"remediations,omitempty"  yaml:"remediations,omitempty"`
}
