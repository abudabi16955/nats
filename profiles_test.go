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
