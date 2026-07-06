package types

import (
	"reflect"
	"testing"
)

func TestSplitFields(t *testing.T) {
	cases := []struct {
		in   string
		want []string
	}{
		{"id,title,created_time", []string{"id", "title", "created_time"}},
		{" id , title ", []string{"id", "title"}},
		{"id,,title,", []string{"id", "title"}},
		{"", []string{}},
	}
	for _, c := range cases {
		if got := SplitFields(c.in); !reflect.DeepEqual(got, c.want) {
			t.Errorf("SplitFields(%q) = %v, want %v", c.in, got, c.want)
		}
	}
}

func TestDecodeItemList(t *testing.T) {
	in := `{"items":[{"id":"a","title":"One","created_time":1778424685368},` +
		`{"id":"b","title":"Two","created_time":1777366891668}],"has_more":true}`
	items, hasMore, err := DecodeItemList(in)
	if err != nil {
		t.Fatalf("DecodeItemList error: %v", err)
	}
	if !hasMore {
		t.Errorf("hasMore = false, want true")
	}
	if len(items) != 2 {
		t.Fatalf("got %d items, want 2", len(items))
	}
	// UseNumber must keep timestamps as integers, not floats.
	if got := FormatItemFields(items[0], []string{"created_time"}); got != "1778424685368" {
		t.Errorf("created_time = %q, want %q", got, "1778424685368")
	}
}

func TestFormatItemFields(t *testing.T) {
	item := map[string]any{"id": "abc", "title": "Hello World"}

	if got := FormatItemFields(item, []string{"id", "title"}); got != "abc\tHello World" {
		t.Errorf("got %q, want %q", got, "abc\tHello World")
	}
	// Missing field renders as an empty column, preserving position.
	if got := FormatItemFields(item, []string{"id", "missing", "title"}); got != "abc\t\tHello World" {
		t.Errorf("got %q, want %q", got, "abc\t\tHello World")
	}
}
