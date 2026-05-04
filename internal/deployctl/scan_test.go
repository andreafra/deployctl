package deployctl

import "testing"

func TestBuildRowsCreatesNestedFolders(t *testing.T) {
	t.Parallel()

	projects := []Project{
		{RelPath: `team\service-a`, Name: "service-a"},
		{RelPath: `team\platform\service-b`, Name: "service-b"},
	}

	rows := BuildRows(projects)
	if len(rows) != 4 {
		t.Fatalf("len(rows) = %d, want 4", len(rows))
	}

	want := []struct {
		kind  RowKind
		name  string
		depth int
	}{
		{kind: FolderRow, name: "team", depth: 0},
		{kind: ProjectRow, name: "service-a", depth: 1},
		{kind: FolderRow, name: "platform", depth: 1},
		{kind: ProjectRow, name: "service-b", depth: 2},
	}

	for i, row := range rows[:4] {
		if row.Kind != want[i].kind || row.Name != want[i].name || row.Depth != want[i].depth {
			t.Fatalf("row %d = (%v, %q, %d), want (%v, %q, %d)", i, row.Kind, row.Name, row.Depth, want[i].kind, want[i].name, want[i].depth)
		}
	}
}
