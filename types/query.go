package types

import (
	"encoding/json"
	"fmt"
	"strings"
)

// SplitFields parses a comma-separated field list (e.g. "id,title,created_time")
// into a trimmed slice, dropping empty entries.
func SplitFields(fields string) []string {
	out := []string{}
	for _, f := range strings.Split(fields, ",") {
		f = strings.TrimSpace(f)
		if f != "" {
			out = append(out, f)
		}
	}
	return out
}

// DecodeItemList decodes a Joplin paginated list response into generic items,
// preserving the has_more flag. Numbers are decoded with UseNumber so integer
// fields such as created_time render as "1778424685368" rather than
// "1.778424685368e+12".
func DecodeItemList(jsonStr string) (items []map[string]any, hasMore bool, err error) {
	dec := json.NewDecoder(strings.NewReader(jsonStr))
	dec.UseNumber()
	var parsed struct {
		Items   []map[string]any `json:"items"`
		HasMore bool             `json:"has_more"`
	}
	if err := dec.Decode(&parsed); err != nil {
		return nil, false, err
	}
	return parsed.Items, parsed.HasMore, nil
}

// FormatItemFields renders the requested fields of one item as a tab-separated
// line, one column per field in the given order. A field the item does not
// carry renders as an empty column.
func FormatItemFields(item map[string]any, fields []string) string {
	cols := make([]string, len(fields))
	for i, f := range fields {
		if v, ok := item[f]; ok && v != nil {
			cols[i] = fmt.Sprintf("%v", v)
		}
	}
	return strings.Join(cols, "\t")
}
