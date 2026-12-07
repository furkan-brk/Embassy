package embassyfed

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

func TestSplitLorePreservesStructuredRows(t *testing.T) {
	rows := make([]int, 51)
	var csv strings.Builder
	csv.WriteString("row;note\n")
	for i := range rows {
		rows[i] = i
		fmt.Fprintf(&csv, "%d;\"line one\nline two\"\n", i)
	}
	encoded, err := json.Marshal(map[string]any{"shipments": rows})
	if err != nil {
		t.Fatal(err)
	}
	parts, err := splitLore(encoded, "json", ';')
	if err != nil || len(parts) != 3 || parts[2] != `{"shipments":[50]}` {
		t.Fatalf("json parts: %v, %v", parts, err)
	}
	parts, err = splitLore([]byte(csv.String()), "csv", ';')
	if err != nil || len(parts) != 3 || parts[2] != "row;note\n50;\"line one\nline two\"\n" {
		t.Fatalf("csv parts: %d, %v", len(parts), err)
	}
}
