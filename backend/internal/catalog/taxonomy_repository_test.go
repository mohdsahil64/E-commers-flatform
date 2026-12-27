package catalog

import "testing"

func TestBuildTreePreservesChildrenAndNestedDescendants(t *testing.T) {
	rootID, childID := "root", "child"
	got := BuildTree([]Category{
		{ID: rootID, Name: "Clothing"},
		{ID: childID, ParentID: &rootID, Name: "Topwear"},
		{ID: "leaf", ParentID: &childID, Name: "Shirts"},
	})

	if len(got) != 1 || got[0].ID != rootID {
		t.Fatalf("expected one root category, got %#v", got)
	}
	if len(got[0].Children) != 1 || got[0].Children[0].ID != childID {
		t.Fatalf("root child missing from tree: %#v", got[0])
	}
	if len(got[0].Children[0].Children) != 1 || got[0].Children[0].Children[0].ID != "leaf" {
		t.Fatalf("nested descendant missing from tree: %#v", got[0].Children[0])
	}
}

func TestBuildTreeKeepsOrphanAsRoot(t *testing.T) {
	got := BuildTree([]Category{{ID: "orphan", ParentID: stringPointer("missing"), Name: "Unlinked"}})
	if len(got) != 1 || got[0].ID != "orphan" {
		t.Fatalf("expected orphan category to remain visible as root, got %#v", got)
	}
}

func stringPointer(value string) *string { return &value }
