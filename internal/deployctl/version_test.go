package deployctl

import (
	"os"
	"path/filepath"
	"testing"
)

func TestBumpVersion(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		current string
		bump    BumpType
		want    string
	}{
		{name: "patch", current: "1.2.3", bump: BumpPatch, want: "1.2.4"},
		{name: "minor", current: "1.2.3", bump: BumpMinor, want: "1.3.0"},
		{name: "major", current: "1.2.3", bump: BumpMajor, want: "2.0.0"},
		{name: "suffix", current: "v1.2.3-SNAPSHOT", bump: BumpPatch, want: "1.2.4"},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := BumpVersion(tt.current, tt.bump)
			if err != nil {
				t.Fatalf("BumpVersion returned error: %v", err)
			}
			if got != tt.want {
				t.Fatalf("BumpVersion() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestReadAndWriteGradleVersion(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	path := filepath.Join(dir, "build.gradle.kts")
	content := "plugins { java }\nversion = \"1.2.3-SNAPSHOT\"\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	current, err := ReadGradleVersion(path)
	if err != nil {
		t.Fatalf("ReadGradleVersion returned error: %v", err)
	}
	if current != "1.2.3" {
		t.Fatalf("ReadGradleVersion() = %q, want %q", current, "1.2.3")
	}

	if err := WriteGradleVersion(path, "1.2.4"); err != nil {
		t.Fatalf("WriteGradleVersion returned error: %v", err)
	}
	updated, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	want := "plugins { java }\nversion = \"1.2.4\"\n"
	if string(updated) != want {
		t.Fatalf("updated file = %q, want %q", string(updated), want)
	}
}
