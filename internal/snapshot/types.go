package snapshot

import "time"

// Snapshot represents a local btrfs read-only snapshot.
// Local snapshots are profile-agnostic; the Profile field is empty.
// Profile association is determined at prune/send time by timestamp ordering.
type Snapshot struct {
	Path        string    // absolute path to the snapshot subvolume
	SourceSlug  string    // derived from source subvolume path
	CreatedAt   time.Time // parsed from snapshot filename (UTC)
}