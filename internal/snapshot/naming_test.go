package snapshot

import (
	"testing"
	"time"
)

func TestSlug(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"/home", "home"},
		{"/var/lib", "var-lib"},
		{"simple", "simple"},
		{"/a/b/c/d", "a-b-c-d"},
		{"///leading", "leading"},
		{"trailing///", "trailing"},
	}

	for _, tt := range tests {
		if got := slug(tt.input); got != tt.expected {
			t.Errorf("slug(%q) = %q, want %q", tt.input, got, tt.expected)
		}
	}
}

func TestFormatAndParseTime(t *testing.T) {
	now := time.Date(2026, 5, 16, 14, 30, 45, 0, time.UTC)
	formatted := formatTime(now)
	if formatted != "20260516T143045Z" {
		t.Errorf("formatTime(%v) = %q, want 20260516T143045Z", now, formatted)
	}

	parsed, err := parseTime(formatted)
	if err != nil {
		t.Errorf("parseTime(%q) error: %v", formatted, err)
	}
	if parsed.UTC() != now {
		t.Errorf("parseTime(%q) = %v, want %v", formatted, parsed, now)
	}
}

func TestParseTimeInvalid(t *testing.T) {
	_, err := parseTime("invalid")
	if err == nil {
		t.Error("parseTime(\"invalid\") expected error, got nil")
	}
}

func TestLocalSnapshotName(t *testing.T) {
	subvolume := "/home"
	tm := time.Date(2026, 5, 16, 14, 30, 45, 0, time.UTC)
	name := LocalSnapshotName(subvolume, tm)
	expected := "home_20260516T143045Z"
	if name != expected {
		t.Errorf("LocalSnapshotName(%q, %v) = %q, want %q", subvolume, tm, name, expected)
	}

	slug, parsed, ok := ParseLocalSnapshotName(name)
	if !ok {
		t.Error("ParseLocalSnapshotName failed to parse valid name")
	}
	if slug != "home" {
		t.Errorf("ParseLocalSnapshotName slug = %q, want home", slug)
	}
	if parsed.UTC() != tm {
		t.Errorf("ParseLocalSnapshotName time = %v, want %v", parsed, tm)
	}
}

func TestRemoteFullSendName(t *testing.T) {
	subvolume := "/var/lib"
	tm := time.Date(2026, 5, 16, 0, 0, 0, 0, time.UTC)
	name := RemoteFullSendName(subvolume, tm)
	expected := "var-lib_full_20260516T000000Z.btrfs.xz"
	if name != expected {
		t.Errorf("RemoteFullSendName(%q, %v) = %q, want %q", subvolume, tm, name, expected)
	}

	slug, parsed, ok := ParseRemoteFullSendName(name)
	if !ok {
		t.Error("ParseRemoteFullSendName failed to parse valid name")
	}
	if slug != "var-lib" {
		t.Errorf("ParseRemoteFullSendName slug = %q, want var-lib", slug)
	}
	if parsed.UTC() != tm {
		t.Errorf("ParseRemoteFullSendName time = %v, want %v", parsed, tm)
	}
}

func TestRemoteIncrlSendName(t *testing.T) {
	subvolume := "/home"
	profile := "daily"
	tm := time.Date(2026, 5, 16, 14, 30, 45, 0, time.UTC)
	name := RemoteIncrlSendName(subvolume, profile, tm)
	expected := "home_incr_daily_20260516T143045Z.btrfs.xz"
	if name != expected {
		t.Errorf("RemoteIncrlSendName(%q, %q, %v) = %q, want %q", subvolume, profile, tm, name, expected)
	}

	slug, prof, parsed, ok := ParseRemoteIncrlSendName(name)
	if !ok {
		t.Error("ParseRemoteIncrlSendName failed to parse valid name")
	}
	if slug != "home" {
		t.Errorf("ParseRemoteIncrlSendName slug = %q, want home", slug)
	}
	if prof != "daily" {
		t.Errorf("ParseRemoteIncrlSendName profile = %q, want daily", prof)
	}
	if parsed.UTC() != tm {
		t.Errorf("ParseRemoteIncrlSendName time = %v, want %v", parsed, tm)
	}
}

func TestParseRemoteIncrlSendNameInvalid(t *testing.T) {
	_, _, _, ok := ParseRemoteIncrlSendName("not_a_valid_name.btrfs.xz")
	if ok {
		t.Error("ParseRemoteIncrlSendName(\"not_a_valid_name.btrfs.xz\") expected invalid, got valid")
	}
}