# btrfs-bkp Project Specification

## Overview
btrfs-bkp is a backup utility designed for Btrfs-based systems. It focuses on reliable snapshot management and efficient backup synchronization to remote storage.

## Core Features

### Snapshot Manager
btrfs-bkp provides snapshot management for Btrfs subvolumes.
Capabilities include:
- Creating snapshots on demand or on a schedule
- Managing snapshot retention policies
- Cleaning up old snapshots automatically
Snapshots act as restore points and provide the foundation for incremental backups.

### Incremental and Full Remote Backups
btrfs-bkp supports both:
- Full backups
- Incremental backups
Using Btrfs incremental send streams, the tool can efficiently transfer only changed data between snapshots.
Benefits include:
- Reduced bandwidth usage
- Faster backup windows
- Efficient storage utilization

## Architecture

### High-Level Design
The application follows a modular architecture with four main components:
1. Snapshot Manager - Handles creation, deletion, and listing of Btrfs snapshots
2. Backup Engine - Performs full and incremental backups using Btrfs send/receive
3. Remote Sync - Transfers backup streams to remote destinations (SSH, local filesystem)
4. State Management - Tracks backup history and determines when backups are due

### Module Structure
```
btrfs-bkp/
├── cmd/
│   └── btrfs-bkp/          # Main CLI application
├── internal/
│   ├── snapshot/           # Snapshot management logic
│   ├── backup/             # Backup engine (full/incremental)
│   ├── destination/        # Remote transfer mechanisms
│   ├── state/              # State persistence
│   ├── config/             # Configuration handling
│   └── runner/             # Orchestration logic
├── pkg/
│   └── util/               # Utility functions
└── docs/                   # Documentation
```

### Key Design Decisions
1. **Language**: Go 1.20+ for performance and concurrency support
2. **Snapshot Implementation**: Uses native Btrfs ioctls and filesystem commands via exec
3. **Incremental Backups**: Leverages Btrfs send/receive with --incremental flag
4. **Configuration**: YAML-based configuration file with environment variable overrides
5. **Remote Transfers**: SSH pipe for secure transport, with fallback to local filesystem
6. **State Tracking**: JSON file to track last snapshot/send/prune times per volume/profile

## APIs and Interfaces

### CLI Interface
```
btrfs-bkp [command] [options]

Commands:
  snapshot   Manage Btrfs snapshots
  backup     Perform backup operations
  prune      Remove old snapshots/backups
  state      View or manipulate state file
  version    Print version information
  help       Help about any command
```

### Internal Interfaces
- SnapshotManager interface: Create, Delete, List snapshots
- BackupEngine interface: FullBackup, IncrementalBackup
- Destination interface: SendStream, ReceiveStream
- StateManager interface: LoadState, SaveState, IsDue
- ConfigManager interface: LoadConfig, ValidateConfig

## Configuration
- Default config location: `~/.config/btrfs-bkp/config.yaml`
- Environment variable prefix: `BTRFS_BKP_`
- Configuration sections:
  - volumes: List of subvolumes to backup with their source paths
  - profiles: Retention policies (frequency, keep_local, keep_remote, full_send_every)
  - destinations: Where to send backups (type: ssh|local, path, hostname, username, etc.)
  - global: Logging level, temporary directory, etc.
  - Example:
    ```yaml
    volumes:
      - name: root
        path: /
        readonly: true
    
    profiles:
      - name: hourly
        frequency: "1h"
        keep_local: 24
        keep_remote: 720
        full_send_every: 24
    
    destinations:
      - name: local-backup
        type: local
        path: /mnt/backups/btrfs
      - name: remote-server
        type: ssh
        hostname: backup.example.com
        username: btrfs
        path: /backups/btrfs
        key_file: ~/.ssh/btrfs_key
    ```

## Security Considerations
- SSH key-based authentication for remote transfers
- No plaintext password storage
- Config file permissions (0600)
- Principle of least privilege for system operations (avoid running as root when possible)
- Validation of all inputs to prevent injection attacks

## Testing Strategy
- Unit tests for all internal packages (≥80% coverage)
- Integration tests with Btrfs filesystem (requires root/sudo or user_subvol_rmount allowed)
- End-to-end test scenarios:
  1. Snapshot creation and deletion
  2. Full backup to local directory
  3. Incremental backup after changes
  4. Remote transfer via SSH
  5. Pruning old snapshots/backups
  6. State persistence across runs
- Test matrix: Different Btrfs configurations, network conditions, edge cases

## Build and Deployment
- Build: `go build -ldflags="-X main.version=$(git describe --tags --always --dirty)" -o btrfs-bkp ./cmd/btrfs-bkp`
- Cross-compilation: Supported via Go toolchain
- Distribution: Static binary or Debian/RPM packages
- Dependencies: None beyond standard Go library and Btrfs tools (btrfs-progs)
- Installation: Copy binary to `/usr/local/bin` or via package manager
- Systemd service/timer available for automated backups

## Future Enhancements
- Encryption at rest for remote backups (age or GPG)
- Cloud storage providers (S3, Google Cloud Storage) via rclone or native implementations
- Web-based monitoring dashboard
- Email/Slack notifications for backup status
- GUI configuration tool
- Plugin architecture for custom destination types