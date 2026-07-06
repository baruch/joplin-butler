package types

import (
	"strings"
	"testing"
)

func TestItemInfoDetailedString(t *testing.T) {
	info := ItemInfo{
		ID:       "abc123",
		Title:    "My Folder",
		ParentID: "parent456",
	}

	out := info.DetailedString()

	if strings.Contains(out, "%!v(MISSING)") {
		t.Fatalf("DetailedString has a format error: %q", out)
	}

	want := "ID: abc123\n" +
		"Title: My Folder\n" +
		"ParentID: parent456"
	if out != want {
		t.Errorf("DetailedString() = %q, want %q", out, want)
	}
}
