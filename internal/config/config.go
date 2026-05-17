package config

import (
	"errors"
	"fmt"
	"io/ioutil"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v2"
)

// LoadConfig loads the main configuration from config.yaml.
func LoadConfig(configDir string) (*GlobalConfig, error) {
	// Load main config file
	mainConfigPath := filepath.Join(configDir, "config.yaml")
	mainData, err := ioutil.ReadFile(mainConfigPath)
	if err != nil {
		return nil, fmt.Errorf("reading config file %s: %w", mainConfigPath, err)
	}

	var config GlobalConfig
	if err := yaml.Unmarshal(mainData, &config); err != nil {
		return nil, fmt.Errorf("parsing config file %s: %w", mainConfigPath, err)
	}

	// Validate required sections
	if config.Profiles == nil {
		return nil, errors.New("profiles section is required in config")
	}
	if config.Destinations == nil {
		return nil, errors.New("destinations section is required in config")
	}
	if config.Defaults.SnapshotDir == "" {
		return nil, errors.New("defaults.snapshot_dir is required in config")
	}
	if config.Defaults.ConfigDir == "" {
		return nil, errors.New("defaults.config_dir is required in config")
	}

	// Load and validate volume configs
	volumes, err := LoadVolumeConfigs(configDir)
	if err != nil {
		return nil, err
	}

	// Validate the entire configuration
	if err := config.Validate(volumes); err != nil {
		return nil, err
	}

	// Merge defaults after validation (so we can use the snapshot dir in validation if needed)
	MergeDefaults(&config, volumes)

	return &config, nil
}

// Validate checks the entire configuration for validity.
// volumes is the map of volume configs loaded from volumes.d/
func (c *GlobalConfig) Validate(volumes map[string]*VolumeConfig) error {
	if err := c.validateProfiles(); err != nil {
		return err
	}
	if err := c.validateDestinations(); err != nil {
		return err
	}
	if err := c.validateVolumes(volumes); err != nil {
		return err
	}
	if err := c.validateCrossReferences(volumes); err != nil {
		return err
	}
	return nil
}

// validateProfiles checks all profiles for validity.
func (c *GlobalConfig) validateProfiles() error {
	for name, profile := range c.Profiles {
		if err := profile.Validate(name); err != nil {
			return err
		}
	}
	return nil
}

// validateDestinations checks all destinations for validity.
func (c *GlobalConfig) validateDestinations() error {
	for name, dest := range c.Destinations {
		if err := dest.Validate(name); err != nil {
			return err
		}
	}
	return nil
}

// validateVolumes checks all volume configs for validity.
func (c *GlobalConfig) validateVolumes(volumes map[string]*VolumeConfig) error {
	for slug, volume := range volumes {
		if volume.Source.Subvolume == "" {
			return fmt.Errorf("volume %s: source.subvolume is required", slug)
		}
		if len(volume.Profiles) == 0 {
			return fmt.Errorf("volume %s: at least one profile is required", slug)
		}
	}
	return nil
}

// validateCrossReferences checks that profile and destination references in volumes exist.
func (c *GlobalConfig) validateCrossReferences(volumes map[string]*VolumeConfig) error {
	for slug, volume := range volumes {
		// Check that all profiles referenced in the volume exist
		for _, profileName := range volume.Profiles {
			if _, exists := c.Profiles[profileName]; !exists {
				return fmt.Errorf("volume %s: profile %q referenced but not defined in config", slug, profileName)
			}
		}
		
		// Check that the destination referenced in the volume exists (if set)
		if volume.Destination != "" {
			if _, exists := c.Destinations[volume.Destination]; !exists {
				return fmt.Errorf("volume %s: destination %q referenced but not defined in config", slug, volume.Destination)
			}
		}
	}
	return nil
}

// LoadVolumeConfigs loads all volume configurations from volumes.d/
func LoadVolumeConfigs(configDir string) (map[string]*VolumeConfig, error) {
	volumes := make(map[string]*VolumeConfig)
	volumesDir := filepath.Join(configDir, "volumes.d")

	files, err := ioutil.ReadDir(volumesDir)
	if err != nil {
		if os.IsNotExist(err) {
			return volumes, nil // no volumes directory is okay
		}
		return nil, fmt.Errorf("reading volumes directory %s: %w", volumesDir, err)
	}

	for _, file := range files {
		if file.IsDir() || !strings.HasSuffix(file.Name(), ".yaml") {
			continue // skip directories and non-yaml files
		}

		volumePath := filepath.Join(volumesDir, file.Name())
		data, err := ioutil.ReadFile(volumePath)
		if err != nil {
			return nil, fmt.Errorf("reading volume file %s: %w", volumePath, err)
		}

		var volumeConfig VolumeConfig
		if err := yaml.Unmarshal(data, &volumeConfig); err != nil {
			return nil, fmt.Errorf("parsing volume file %s: %w", volumePath, err)
		}

		// Validate volume config
		if volumeConfig.Source.Subvolume == "" {
			return nil, fmt.Errorf("volume %s: source.subvolume is required", file.Name())
		}
		if len(volumeConfig.Profiles) == 0 {
			return nil, fmt.Errorf("volume %s: at least one profile is required", file.Name())
		}

		// Validate that all profiles exist in the main config (will be done later when we have both)
		// For now, just store the volume config
		volumes[strings.TrimSuffix(file.Name(), filepath.Ext(file.Name()))] = &volumeConfig
	}

	return volumes, nil
}

// MergeDefaults applies global defaults to volume configs where not overridden.
func MergeDefaults(config *GlobalConfig, volumes map[string]*VolumeConfig) {
	for slug, volume := range volumes {
		if volume.Source.SnapshotDir == "" {
			volume.Source.SnapshotDir = config.Defaults.SnapshotDir
		}
		// Note: StateFile override would be handled at a higher level
		_ = slug // unused but kept for potential future use
	}
}