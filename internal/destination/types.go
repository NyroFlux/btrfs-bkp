package destination

import "time"

// RemoteFile represents a compressed btrfs send stream at a destination.
type RemoteFile struct {
	Name        string    // filename at the destination (no directory prefix)
	SourceSlug  string    // derived from filename
	Profile     string    // profile name for incr files; "" for full files
	IsFull      bool      // true for full sends, false for incrementals
	CreatedAt   time.Time // parsed from filename timestamp (UTC)
}