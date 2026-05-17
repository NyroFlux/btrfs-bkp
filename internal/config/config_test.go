package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestLoadConfig(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()

	// Create a valid config file
	configYAML := `
profiles:
  hourly:
    frequency: 1h
    keep_local: 24
    keep_remote: 48
    full_send_every: 24
destinations:
  local_backup:
    type: local
    path: /mnt/backup/btrfs
    compression: xz
    compression_level: 6
defaults:
  snapshot_dir: /.snapshots
  config_dir: /etc/btrfs-bkp
`
	err := os.WriteFile(filepath.Join(tmpDir, "config.yaml"), []byte(configYAML), 0o644)
	require.NoError(t, err)

	// Load the config
	cfg, err := LoadConfig(tmpDir)
	require.NoError(t, err)

	// Check that we loaded the expected values
	require.NotNil(t, cfg)
	require.Len(t, cfg.Profiles, 1)
	require.NotNil(t, cfg.Profiles["hourly"])
	require.Equal(t, "1h", cfg.Profiles["hourly"].Frequency)
	require.Equal(t, 24, cfg.Profiles["hourly"].KeepLocal)
	require.Equal(t, 48, cfg.Profiles["hourly"].KeepRemote)
	require.Equal(t, 24, cfg.Profiles["hourly"].FullSendEvery)

	require.Len(t, cfg.Destinations, 1)
	require.NotNil(t, cfg.Destinations["local_backup"])
	require.Equal(t, "local", cfg.Destinations["local_backup"].Type)
	require.Equal(t, "/mnt/backup/btrfs", cfg.Destinations["local_backup"].Path)
	require.Equal(t, "xz", cfg.Destinations["local_backup"].Compression)
	require.Equal(t, 6, cfg.Destinations["local_backup"].CompressionLevel)

	require.Equal(t, "/.snapshots", cfg.Defaults.SnapshotDir)
	require.Equal(t, "/etc/btrfs-bkp", cfg.Defaults.ConfigDir)
}

func TestLoadConfigMissingRequiredSection(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()

	// Test missing profiles
	configYAML := `
destinations:
  local_backup:
    type: local
    path: /mnt/backup/btrfs
    compression: xz
    compression_level: 6
defaults:
  snapshot_dir: /.snapshots
  config_dir: /etc/btrfs-bkp
`
	err := os.WriteFile(filepath.Join(tmpDir, "config.yaml"), []byte(configYAML), 0o644)
	require.NoError(t, err)

	_, err = LoadConfig(tmpDir)
	require.Error(t, err)
	require.Contains(t, err.Error(), "profiles section is required")

	// Test missing destinations
	configYAML = `
profiles:
  hourly:
    frequency: 1h
    keep_local: 24
    keep_remote: 48
    full_send_every: 24
defaults:
  snapshot_dir: /.snapshots
  config_dir: /etc/btrfs-bkp
`
	err = os.WriteFile(filepath.Join(tmpDir, "config.yaml"), []byte(configYAML), 0o644)
	require.NoError(t, err)

	_, err = LoadConfig(tmpDir)
	require.Error(t, err)
	require.Contains(t, err.Error(), "destinations section is required")

	// Test missing snapshot_dir in defaults
	configYAML = `
profiles:
  hourly:
    frequency: 1h
    keep_local: 24
    keep_remote: 48
    full_send_every: 24
destinations:
  local_backup:
    type: local
    path: /mnt/backup/btrfs
    compression: xz
    compression_level: 6
defaults:
  config_dir: /etc/btrfs-bkp
`
	err = os.WriteFile(filepath.Join(tmpDir, "config.yaml"), []byte(configYAML), 0o644)
	require.NoError(t, err)

	_, err = LoadConfig(tmpDir)
	require.Error(t, err)
	require.Contains(t, err.Error(), "defaults.snapshot_dir is required")

	// Test missing config_dir in defaults
	configYAML = `
profiles:
  hourly:
    frequency: 1h
    keep_local: 24
    keep_remote: 48
    full_send_every: 24
destinations:
  local_backup:
    type: local
    path: /mnt/backup/btrfs
    compression: xz
    compression_level: 6
defaults:
  snapshot_dir: /.snapshots
`
	err = os.WriteFile(filepath.Join(tmpDir, "config.yaml"), []byte(configYAML), 0o644)
	require.NoError(t, err)

	_, err = LoadConfig(tmpDir)
	require.Error(t, err)
	require.Contains(t, err.Error(), "defaults.config_dir is required")
}

func TestLoadVolumeConfigs(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()

	// Create a volumes.d directory with two volume files
	volumesDir := filepath.Join(tmpDir, "volumes.d")
	err := os.MkdirAll(volumesDir, 0o755)
	require.NoError(t, err)

	// home.yaml
	homeYAML := `
source:
  subvolume: /home
  snapshot_dir: /home/.snapshots
profiles:
  - hourly
  - daily
destination: local_backup
`
	err = os.WriteFile(filepath.Join(volumesDir, "home.yaml"), []byte(homeYAML), 0o644)
	require.NoError(t, err)

	// root.yaml
	rootYAML := `
source:
  subvolume: /root
profiles:
  - weekly
  - monthly
`
	err = os.WriteFile(filepath.Join(volumesDir, "root.yaml"), []byte(rootYAML), 0o644)
	require.NoError(t, err)

	// Load the volume configs
	volumes, err := LoadVolumeConfigs(tmpDir)
	require.NoError(t, err)

	// Check that we loaded two volumes
	require.Len(t, volumes, 2)

	// Check home volume
	homeVol, ok := volumes["home"]
	require.True(t, ok)
	require.NotNil(t, homeVol)
	require.Equal(t, "/home", homeVol.Source.Subvolume)
	require.Equal(t, "/home/.snapshots", homeVol.Source.SnapshotDir)
	require.Len(t, homeVol.Profiles, 2)
	require.Contains(t, homeVol.Profiles, "hourly")
	require.Contains(t, homeVol.Profiles, "daily")
	require.Equal(t, "local_backup", homeVol.Destination)

	// Check root volume
	rootVol, ok := volumes["root"]
	require.True(t, ok)
	require.NotNil(t, rootVol)
	require.Equal(t, "/root", rootVol.Source.Subvolume)
	require.Empty(t, rootVol.Source.SnapshotDir) // not set, so should be empty
	require.Len(t, rootVol.Profiles, 2)
	require.Contains(t, rootVol.Profiles, "weekly")
	require.Contains(t, rootVol.Profiles, "monthly")
	require.Empty(t, rootVol.Destination) // not set
}

func TestLoadVolumeConfigsEmptyDir(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()

	// Don't create volumes.d directory, so it should be empty
	volumes, err := LoadVolumeConfigs(tmpDir)
	require.NoError(t, err)
	require.Empty(t, volumes)
}

func TestLoadVolumeConfigsInvalidYAML(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()

	volumesDir := filepath.Join(tmpDir, "volumes.d")
	err := os.MkdirAll(volumesDir, 0o755)
	require.NoError(t, err)

	// Create an invalid YAML file
	invalidYAML := `
source:
  subvolume: /home
profiles:
  - hourly
  - daily
destination: local_backup
invalid: : :
`
	err = os.WriteFile(filepath.Join(volumesDir, "bad.yaml"), []byte(invalidYAML), 0o644)
	require.NoError(t, err)

	_, err = LoadVolumeConfigs(tmpDir)
	require.Error(t, err)
	require.Contains(t, err.Error(), "parsing volume file")
}

func TestMergeDefaults(t *testing.T) {
	t.Parallel()

	// Create a global config
	config := &GlobalConfig{
		Profiles: map[string]Profile{
			"hourly": {
				Frequency:   "1h",
				KeepLocal:   24,
				KeepRemote:  48,
				FullSendEvery: 24,
			},
		},
		Destinations: map[string]DestinationConfig{
			"local_backup": {
				Type:            "local",
				Path:            "/mnt/backup/btrfs",
				Compression:     "xz",
				CompressionLevel: 6,
			},
		},
		Defaults: Defaults{
			SnapshotDir: "/.snapshots",
			ConfigDir:   "/etc/btrfs-bkp",
		},
	}

	// Create volume configs
	volumes := map[string]*VolumeConfig{
		"home": {
			Source: VolumeSource{
				Subvolume: "/home",
				// SnapshotDir is empty, so it should be set to the default
			},
			Profiles: []string{"hourly"},
			Destination: "local_backup",
		},
		"root": {
			Source: VolumeSource{
				Subvolume:   "/root",
				SnapshotDir: "/root/.snapshots", // already set, so should not be changed
			},
			Profiles: []string{"hourly"},
			Destination: "local_backup",
		},
	}

	// Apply defaults
	MergeDefaults(config, volumes)

	// Check that the home volume got the default snapshot dir
	require.Equal(t, "/.snapshots", volumes["home"].Source.SnapshotDir)

	// Check that the root volume kept its own snapshot dir
	require.Equal(t, "/root/.snapshots", volumes["root"].Source.SnapshotDir)
}