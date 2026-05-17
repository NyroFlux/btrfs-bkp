package snapshot

import (
	"fmt"
	"strings"
	"time"
)

// slug returns a slugified version of the input string.
// Path with '/' replaced by '-', leading and trailing '-' stripped.
func slug(s string) string {
	s = strings.ReplaceAll(s, "/", "-")
	s = strings.Trim(s, "-")
	return s
}

// formatTime formats time.Time as YYYYMMDDTHHmmssZ (UTC, lexicographically sortable).
func formatTime(t time.Time) string {
	return t.UTC().Format("20060102T150405Z")
}

// parseTime parses a timestamp string in format YYYYMMDDTHHmmssZ.
// Returns zero time on failure.
func parseTime(s string) (time.Time, error) {
	return time.Parse("20060102T150405Z", s)
}

// LocalSnapshotName generates the name for a local btrfs snapshot.
// Format: <subvolume-slug>_<timestamp>
func LocalSnapshotName(subvolume string, t time.Time) string {
	return fmt.Sprintf("%s_%s", slug(subvolume), formatTime(t))
}

// RemoteFullSendName generates the name for a remote full send file.
// Format: <subvolume-slug>_full_<timestamp>.btrfs.xz
func RemoteFullSendName(subvolume string, t time.Time) string {
	return fmt.Sprintf("%s_full_%s.btrfs.xz", slug(subvolume), formatTime(t))
}

// RemoteIncrlSendName generates the name for a remote incremental send file.
// Format: <subvolume-slug>_incr_<profile>_<timestamp>.btrfs.xz
func RemoteIncrlSendName(subvolume, profile string, t time.Time) string {
	return fmt.Sprintf("%s_incr_%s_%s.btrfs.xz", slug(subvolume), profile, formatTime(t))
}

// ParseLocalSnapshotName extracts subvolume slug and timestamp from a local snapshot name.
// Returns (slug, timestamp, true) on success, (zero values, false) on failure.
func ParseLocalSnapshotName(name string) (string, time.Time, bool) {
	// Expected format: <slug>_<timestamp>
	parts := strings.SplitN(name, "_", 2)
	if len(parts) != 2 {
		return "", time.Time{}, false
	}
	slugPart := parts[0]
	timePart := parts[1]

	t, err := parseTime(timePart)
	if err != nil {
		return "", time.Time{}, false
	}
	return slugPart, t, true
}

// ParseRemoteFullSendName extracts subvolume slug and timestamp from a remote full send name.
// Returns (slug, timestamp, true) on success, (zero values, false) on failure.
func ParseRemoteFullSendName(name string) (string, time.Time, bool) {
	// Expected format: <slug>_full_<timestamp>.btrfs.xz
	if !strings.HasSuffix(name, ".btrfs.xz") {
		return "", time.Time{}, false
	}
	name = strings.TrimSuffix(name, ".btrfs.xz")
	parts := strings.SplitN(name, "_full_", 2)
	if len(parts) != 2 {
		return "", time.Time{}, false
	}
	slugPart := parts[0]
	timePart := parts[1]

	t, err := parseTime(timePart)
	if err != nil {
		return "", time.Time{}, false
	}
	return slugPart, t, true
}

// ParseRemoteIncrlSendName extracts subvolume slug, profile, and timestamp from a remote incr name.
// Returns (slug, profile, timestamp, true) on success, (zero values, false) on failure.
func ParseRemoteIncrlSendName(name string) (string, string, time.Time, bool) {
	// Expected format: <slug>_incr_<profile>_<timestamp>.btrfs.xz
	if !strings.HasSuffix(name, ".btrfs.xz") {
		return "", "", time.Time{}, false
	}
	name = strings.TrimSuffix(name, ".btrfs.xz")
	parts := strings.SplitN(name, "_incr_", 2)
	if len(parts) != 2 {
		return "", "", time.Time{}, false
	}
	slugPart := parts[0]
	rem := parts[1]
	parts2 := strings.SplitN(rem, "_", 2)
	if len(parts2) != 2 {
		return "", "", time.Time{}, false
	}
	profile := parts2[0]
	timePart := parts2[1]

	t, err := parseTime(timePart)
	if err != nil {
		return "", "", time.Time{}, false
	}
	return slugPart, profile, t, true
}