package state

import (
	"encoding/json"
	"time"
)

// StateFile represents the state file structure.
type StateFile struct {
	Version int                  `json:"version"`
	Entries map[string]EntryList `json:"entries"`
}

// EntryList contains the timestamps for a specific volume/profile combination.
type EntryList struct {
	LastSnapshot time.Time `json:"last_snapshot,omitempty"`
	LastSend     time.Time `json:"last_send,omitempty"`
	LastPrune    time.Time `json:"last_prune,omitempty"`
}

// ZeroTime returns the zero time value for time.Time.
func ZeroTime() time.Time {
	return time.Time{}
}

// IsZeroTime checks if a time is the zero time.
func IsZeroTime(t time.Time) bool {
	return t.IsZero()
}