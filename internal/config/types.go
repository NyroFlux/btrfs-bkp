package config

import (
	"fmt"
	"time"
)

// Profile represents a named retention profile.
type Profile struct {
	Frequency   string `json:"frequency,omitempty" yaml:"frequency,omitempty"` // duration string or "0"
	KeepLocal   int    `json:"keep_local" yaml:"keep_local"`
	KeepRemote  int    `json:"keep_remote" yaml:"keep_remote"`
	FullSendEvery int   `json:"full_send_every,omitempty" yaml:"full_send_every,omitempty"` // 0 disables periodic fulls
}

// Validate checks the profile fields for validity.
// profileName is used in error messages for clarity.
func (p *Profile) Validate(profileName string) error {
	// Validate frequency if it's not empty or "0"
	if p.Frequency != "" && p.Frequency != "0" {
		if _, err := time.ParseDuration(p.Frequency); err != nil {
			return fmt.Errorf("profile %s: invalid frequency %q: %w", profileName, p.Frequency, err)
		}
	}

	// Validate KeepLocal
	if p.KeepLocal < 0 {
		return fmt.Errorf("profile %s: keep_local must be >= 0, got %d", profileName, p.KeepLocal)
	}

	// Validate KeepRemote
	if p.KeepRemote < -1 {
		return fmt.Errorf("profile %s: keep_remote must be >= -1, got %d", profileName, p.KeepRemote)
	}

	// Validate FullSendEvery
	if p.FullSendEvery < 0 {
		return fmt.Errorf("profile %s: full_send_every must be >= 0, got %d", profileName, p.FullSendEvery)
	}

	return nil
}

// DestinationConfig represents a named destination.
type DestinationConfig struct {
	Type            string `json:"type" yaml:"type"` // local (only in v1)
	Path            string `json:"path" yaml:"path"`
	Compression     string `json:"compression" yaml:"compression"` // xz | none
	CompressionLevel int    `json:"compression_level" yaml:"compression_level"` // 1-9 for xz
}

// Validate checks the destination fields for validity.
// destName is used in error messages for clarity.
func (d *DestinationConfig) Validate(destName string) error {
	// Validate Type
	if d.Type != "local" {
		return fmt.Errorf("destination %s: type must be 'local', got %q", destName, d.Type)
	}

	// Validate Path
	if d.Path == "" {
		return fmt.Errorf("destination %s: path is required", destName)
	}

	// Validate Compression
	if d.Compression != "xz" && d.Compression != "none" {
		return fmt.Errorf("destination %s: compression must be 'xz' or 'none', got %q", destName, d.Compression)
	}

	// Validate CompressionLevel
	if d.CompressionLevel < 1 || d.CompressionLevel > 9 {
		return fmt.Errorf("destination %s: compression_level must be between 1 and 9, got %d", destName, d.CompressionLevel)
	}

	return nil
}

// VolumeConfig represents configuration for a source subvolume.
type VolumeConfig struct {
	Source      VolumeSource `json:"source" yaml:"source"`
	Profiles    []string     `json:"profiles" yaml:"profiles"` // at least one required
	Destination string       `json:"destination,omitempty" yaml:"destination,omitempty"` // references a key in destinations
}

// VolumeSource represents the source subvolume configuration.
type VolumeSource struct {
	Subvolume   string `json:"subvolume" yaml:"subvolume"` // absolute path to the btrfs subvolume
	SnapshotDir string `json:"snapshot_dir,omitempty" yaml:"snapshot_dir,omitempty"` // overrides defaults.snapshot_dir
}

// GlobalConfig represents the entire configuration.
type GlobalConfig struct {
	Profiles   map[string]Profile   `json:"profiles" yaml:"profiles"`
	Destinations map[string]DestinationConfig `json:"destinations" yaml:"destinations"`
	Defaults   Defaults             `json:"defaults" yaml:"defaults"`
}

// Defaults represents global defaults.
type Defaults struct {
	SnapshotDir string `json:"snapshot_dir" yaml:"snapshot_dir"`
	ConfigDir   string `json:"config_dir" yaml:"config_dir"`
	StateFile   string `json:"state_file,omitempty" yaml:"state_file,omitempty"` // optional override for state file path
}