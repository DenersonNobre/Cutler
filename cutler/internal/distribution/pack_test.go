package distribution

import "testing"

func TestValidatePackManifestAcceptsValidPack(t *testing.T) {
	manifest := validPackManifest()
	if err := ValidatePackManifest(manifest); err != nil {
		t.Fatalf("ValidatePackManifest() error = %v, want nil", err)
	}
}

func TestValidatePackManifestRejectsEmptyRequiredFields(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*PackManifest)
	}{
		{name: "ID", mutate: func(p *PackManifest) { p.ID = "" }},
		{name: "Name", mutate: func(p *PackManifest) { p.Name = "" }},
		{name: "Version", mutate: func(p *PackManifest) { p.Version = "" }},
		{name: "License", mutate: func(p *PackManifest) { p.License = "" }},
		{name: "Origin", mutate: func(p *PackManifest) { p.Origin = "" }},
		{name: "CoreCompatibility", mutate: func(p *PackManifest) { p.CoreCompatibility = "" }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			manifest := validPackManifest()
			test.mutate(&manifest)
			if err := ValidatePackManifest(manifest); err == nil {
				t.Error("ValidatePackManifest() error = nil, want error")
			}
		})
	}
}

func TestValidatePackManifestRejectsUnconfirmedRights(t *testing.T) {
	manifest := validPackManifest()
	manifest.RightsConfirmed = false
	if err := ValidatePackManifest(manifest); err == nil {
		t.Error("ValidatePackManifest() error = nil, want error")
	}
}

func TestValidatePackManifestRejectsDisallowedLicenses(t *testing.T) {
	for _, license := range []string{"", "reserved", "RESERVED", "private", "PRIVATE", "proprietary", "PROPRIETARY"} {
		t.Run(license, func(t *testing.T) {
			manifest := validPackManifest()
			manifest.License = license
			if err := ValidatePackManifest(manifest); err == nil {
				t.Errorf("ValidatePackManifest() error = nil for license %q, want error", license)
			}
		})
	}
}

func TestValidatePackManifestRejectsSelfDependency(t *testing.T) {
	manifest := validPackManifest()
	manifest.Dependencies = []string{"pack.core", manifest.ID}
	if err := ValidatePackManifest(manifest); err == nil {
		t.Error("ValidatePackManifest() error = nil, want error for self-dependency")
	}
}

func TestValidatePackManifestRejectsEmptyDependency(t *testing.T) {
	manifest := validPackManifest()
	manifest.Dependencies = []string{"pack.core", ""}
	if err := ValidatePackManifest(manifest); err == nil {
		t.Error("ValidatePackManifest() error = nil, want error for empty dependency")
	}
}

func validPackManifest() PackManifest {
	return PackManifest{
		ID: "pack.analytics", Name: "Analytics Pack", Version: "1.0.0",
		License: "MIT", Origin: "https://example.invalid/analytics",
		RightsConfirmed: true, CoreCompatibility: ">=1.0.0",
		Dependencies: []string{"pack.core"},
	}
}
