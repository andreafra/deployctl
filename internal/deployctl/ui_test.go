package deployctl

import "testing"

func TestFilteredRowIndicesMatchesProjectAndFolder(t *testing.T) {
	t.Parallel()

	projects := []Project{
		{RelPath: "team/api", Name: "api", GitStatus: "clean", CurrentVersion: "1.2.3", NextVersion: "1.2.4", Bump: BumpPatch, Deploy: DeployRapid, RapidPreset: RapidPresetDev, Pipeline: "pending"},
		{RelPath: "team/web", Name: "web", GitStatus: "dirty", CurrentVersion: "2.0.0", NextVersion: "2.0.1", Bump: BumpMinor, Deploy: DeployOfficial, RapidPreset: RapidPresetProd, Pipeline: "failed"},
	}

	model := Model{
		projects: projects,
		rows:     BuildRows(projects),
	}

	model.searchQuery = "web"
	got := model.filteredRowIndices()
	if len(got) == 0 {
		t.Fatal("expected at least one row to match project name")
	}

	model.searchQuery = "team"
	got = model.filteredRowIndices()
	if len(got) == 0 {
		t.Fatal("expected at least one row to match folder name")
	}
}

func TestSearchMessage(t *testing.T) {
	t.Parallel()

	if got := searchMessage("", 2); got != "search cleared: 2 matching row(s)" {
		t.Fatalf("searchMessage empty = %q", got)
	}
	if got := searchMessage("web", 1); got != "1 matching row(s) for \"web\"" {
		t.Fatalf("searchMessage query = %q", got)
	}
}
