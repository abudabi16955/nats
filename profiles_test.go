package nats

import (
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestProfileConfigUploadedMSIBackwardCompatibilityAndResourceMapping(t *testing.T) {
	legacy := "profileID: 7\nexclusions: []\ndeployments: []\n"
	var legacyConfig ProfileConfig
	if err := yaml.Unmarshal([]byte(legacy), &legacyConfig); err != nil {
		t.Fatal(err)
	}
	if legacyConfig.UploadedMSI != nil {
		t.Fatalf("legacy payload unexpectedly has uploaded MSI: %#v", legacyConfig.UploadedMSI)
	}

	cfg := ProfileConfig{ProfileID: 7, UploadedMSI: map[string]UploadedMSIPackage{
		"task_42": {PackageID: "df85a1a1-d4de-4ad1-b6df-feca970349d0", SHA256: strings.Repeat("a", 64), Size: 1234},
	}}
	data, err := yaml.Marshal(cfg)
	if err != nil {
		t.Fatal(err)
	}
	var decoded ProfileConfig
	if err := yaml.Unmarshal(data, &decoded); err != nil {
		t.Fatal(err)
	}
	descriptor, ok := decoded.UploadedMSI["task_42"]
	if !ok || descriptor.PackageID != cfg.UploadedMSI["task_42"].PackageID || descriptor.Size != 1234 {
		t.Fatalf("descriptor mapping lost: %#v", decoded.UploadedMSI)
	}
}

func TestProfileConfigYamlTimeout(t *testing.T) {
	cfg := ProfileConfig{
		ProfileID:   12,
		Exclusions:  []string{"ex1"},
		Deployments: []string{"dep1"},
		Timeout:     420,
	}

	data, err := yaml.Marshal(cfg)
	if err != nil {
		t.Fatalf("failed to marshal ProfileConfig: %v", err)
	}

	var parsed ProfileConfig
	if err := yaml.Unmarshal(data, &parsed); err != nil {
		t.Fatalf("failed to unmarshal ProfileConfig: %v", err)
	}

	if parsed.Timeout != 420 {
		t.Fatalf("expected Timeout 420, got %d", parsed.Timeout)
	}
	if parsed.ProfileID != 12 {
		t.Fatalf("expected ProfileID 12, got %d", parsed.ProfileID)
	}
}

func TestUploadedEXEProfileContract(t *testing.T) {
	const wire = `profileID: 73
uploadedEXE:
  task_519_4:
    packageID: 3c5a6eff-112c-4c44-93f1-0ab59cecbb51
    sha256: 149dea3bcbb84c90775dea0633238400e69c016afc50cacc13a415b7a53614ab9
    size: 8192
    silentArgs: '/quiet /norestart'
    executionContext: user
    timeout: 240
    order: 2
    detection:
      displayName: Example Editor
      displayVersion: 4.1.0
`
	var profile ProfileConfig
	if err := yaml.Unmarshal([]byte(wire), &profile); err != nil {
		t.Fatal(err)
	}
	want := UploadedEXEPackage{
		PackageID: "3c5a6eff-112c-4c44-93f1-0ab59cecbb51",
		SHA256:    "149dea3bcbb84c90775dea0633238400e69c016afc50cacc13a415b7a53614ab9",
		Size:      8192, SilentArgs: "/quiet /norestart", ExecContext: "user", Timeout: 240, Order: 2,
		Detection: EXERegistryIdentity{DisplayName: "Example Editor", DisplayVersion: "4.1.0"},
	}
	if got := profile.UploadedEXE["task_519_4"]; len(profile.UploadedEXE) != 1 || got != want || profile.WinGetConfig != nil {
		t.Fatalf("unexpected EXE-only profile: %+v", profile)
	}
	encoded, err := yaml.Marshal(profile)
	if err != nil {
		t.Fatal(err)
	}
	var legacy struct {
		ProfileID int `yaml:"profileID"`
	}
	if err := yaml.Unmarshal(encoded, &legacy); err != nil || legacy.ProfileID != 73 {
		t.Fatalf("legacy response: %+v, %v", legacy, err)
	}
	var decoded ProfileConfig
	if err := yaml.Unmarshal(encoded, &decoded); err != nil || decoded.UploadedEXE["task_519_4"] != want {
		t.Fatalf("round trip: %+v, %v", decoded, err)
	}
	legacyResponse, err := yaml.Marshal(ProfileConfig{ProfileID: 73})
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]any
	if err := yaml.Unmarshal(legacyResponse, &fields); err != nil {
		t.Fatal(err)
	}
	if _, found := fields["uploadedEXE"]; found {
		t.Fatal("empty EXE descriptor map changed the legacy response")
	}
}
