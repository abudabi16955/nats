package nats

import (
	ansiblecfg "github.com/open-uem/openuem-ansible-config/ansible"
	"github.com/open-uem/wingetcfg/wingetcfg"
)

type CfgProfiles struct {
	AgentID             string `json:"agentID,omitempty"`
	ProfileID           int    `json:"profileID,omitempty"`
	SupportsUploadedMSI bool   `json:"supportsUploadedMSI,omitempty"`
	SupportsUploadedEXE bool   `json:"supportsUploadedEXE,omitempty"`
}

// UploadedMSIPackage identifies an uploaded MSI required by one exact profile
// resource. The binary remains outside NATS and is fetched by the agent over its
// authenticated console connection.
type UploadedMSIPackage struct {
	PackageID string `yaml:"packageID" json:"packageID"`
	SHA256    string `yaml:"sha256" json:"sha256"`
	Size      int64  `yaml:"size" json:"size"`
}

// EXERegistryIdentity matches the exact uninstall-registry DisplayName and
// DisplayVersion in the installation's execution scope.
type EXERegistryIdentity struct {
	DisplayName    string `yaml:"displayName" json:"displayName"`
	DisplayVersion string `yaml:"displayVersion" json:"displayVersion"`
}

// UploadedEXEPackage describes one Windows profile task. The package is
// downloaded from the authenticated console, outside of NATS.
type UploadedEXEPackage struct {
	PackageID   string              `yaml:"packageID" json:"packageID"`
	SHA256      string              `yaml:"sha256" json:"sha256"`
	Size        int64               `yaml:"size" json:"size"`
	SilentArgs  string              `yaml:"silentArgs" json:"silentArgs"`
	ExecContext string              `yaml:"executionContext" json:"executionContext"`
	Timeout     int                 `yaml:"timeout,omitempty" json:"timeout,omitempty"` // seconds; zero uses the agent default
	Order       int                 `yaml:"order" json:"order"`
	Detection   EXERegistryIdentity `yaml:"detection" json:"detection"`
}

type ProfileConfig struct {
	ProfileID     int                           `yaml:"profileID"`
	Exclusions    []string                      `yaml:"exclusions"`
	Deployments   []string                      `yaml:"deployments"`
	WinGetConfig  *wingetcfg.WinGetCfg          `yaml:"config,omitempty"`
	AnsibleConfig []*ansiblecfg.AnsiblePlaybook `yaml:"ansible,omitempty"`
	NetBirdConfig []*NetbirdTask                `yaml:"netbird,omitempty"`
	Timeout       int                           `yaml:"timeout,omitempty"`
	UploadedMSI   map[string]UploadedMSIPackage `yaml:"uploadedMSI,omitempty"`
	// UploadedEXE is keyed by the exact task_<id>_<version> name.
	UploadedEXE       map[string]UploadedEXEPackage `yaml:"uploadedEXE,omitempty" json:"uploadedEXE,omitempty"`
	UnsupportedReason string                        `yaml:"unsupportedReason,omitempty"`
}

type TaskStartReport struct {
	ProfileID int    `json:"profileID,omitempty"`
	AgentID   string `json:"agentID,omitempty"`
	TaskID    int    `json:"taskID,omitempty"`
	Name      string `json:"name,omitempty"`
	StartTime string `json:"start_time,omitempty"`
}

type TaskReport struct {
	Name      string `json:"name"`
	Failed    bool   `json:"failed"`
	Timeout   bool   `json:"timeout,omitempty"`
	StartTime string `json:"start_time,omitempty"`
	EndTime   string `json:"end_time"`
	StdOut    string `json:"std_out"`
	StdErr    string `json:"std_err"`
}

type ProfileReport struct {
	ProfileID int          `json:"profileID,omitempty"`
	AgentID   string       `json:"agentID,omitempty"`
	Success   bool         `json:"success,omitempty"`
	Timeout   bool         `json:"timeout,omitempty"`
	Error     string       `json:"error,omitempty"`
	Tasks     []TaskReport `json:"tasks"`
}
