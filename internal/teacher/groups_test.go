package teacher

import (
	"encoding/json"
	"testing"

	"tianyan/internal/protocol"
)

func TestGroupCount(t *testing.T) {
	cases := []struct {
		assign map[string]int
		want   int
	}{
		{nil, 0},
		{map[string]int{"a": 1}, 1},
		{map[string]int{"a": 1, "b": 2, "c": 2, "d": 3}, 3},
		{map[string]int{"a": 0, "b": 4}, 4},
	}
	for _, c := range cases {
		if got := groupCount(c.assign); got != c.want {
			t.Errorf("groupCount(%v) = %d, want %d", c.assign, got, c.want)
		}
	}
}

// TestGroupAssignPayload verifies grouping payload round-trips through the
// protocol envelope (the same bytes the Qt/mobile clients consume).
func TestGroupAssignPayload(t *testing.T) {
	ga := protocol.GroupAssign{Groups: []protocol.GroupMember{
		{ID: "mac-a", Group: 1},
		{ID: "mac-b", Group: 2},
		{ID: "mac-c", Group: 1},
	}}
	msg := protocol.NewMessage("group_assign", ga)
	if msg.Type != "group_assign" {
		t.Fatalf("type = %q", msg.Type)
	}
	var back protocol.GroupAssign
	if err := json.Unmarshal(msg.Data, &back); err != nil {
		t.Fatal(err)
	}
	if len(back.Groups) != 3 || back.Groups[2].Group != 1 {
		t.Fatalf("round-trip lost grouping: %+v", back)
	}
}
