package deployctl

import "testing"

func TestNormalizeRapidPreset(t *testing.T) {
	t.Parallel()

	tests := map[string]RapidPreset{
		"ptest": RapidPresetTest,
		"test":  RapidPresetTest,
		"pdev":  RapidPresetDev,
		"dev":   RapidPresetDev,
		"pprod": RapidPresetProd,
		"prod":  RapidPresetProd,
	}

	for input, want := range tests {
		input := input
		want := want
		t.Run(input, func(t *testing.T) {
			t.Parallel()
			if got := NormalizeRapidPreset(input); got != want {
				t.Fatalf("NormalizeRapidPreset(%q) = %q, want %q", input, got, want)
			}
		})
	}
}

func TestRapidPresetNextAndOptions(t *testing.T) {
	t.Parallel()

	if got := RapidPresetTest.Next(); got != RapidPresetDev {
		t.Fatalf("RapidPresetTest.Next() = %q, want %q", got, RapidPresetDev)
	}
	if got := RapidPresetDev.Next(); got != RapidPresetProd {
		t.Fatalf("RapidPresetDev.Next() = %q, want %q", got, RapidPresetProd)
	}
	if got := RapidPresetProd.Next(); got != RapidPresetTest {
		t.Fatalf("RapidPresetProd.Next() = %q, want %q", got, RapidPresetTest)
	}

	if got := RapidPresetTest.PushOptions(); len(got) != 1 || got[0] != "ci.variable=RELEASE_TEST=true" {
		t.Fatalf("RapidPresetTest.PushOptions() = %#v", got)
	}
	if got := RapidPresetDev.PushOptions(); len(got) != 1 || got[0] != "ci.variable=RELEASE_DEV=true" {
		t.Fatalf("RapidPresetDev.PushOptions() = %#v", got)
	}
	if got := RapidPresetProd.PushOptions(); len(got) != 1 || got[0] != "ci.variable=RELEASE_PROD=true" {
		t.Fatalf("RapidPresetProd.PushOptions() = %#v", got)
	}
}

func TestParseGitLabRemote(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		remote   string
		apiURL   string
		wantHost string
		wantPath string
		wantAPI  string
	}{
		{
			name:     "https",
			remote:   "https://gitlab.example.com/group/project.git",
			wantHost: "gitlab.example.com",
			wantPath: "group/project",
			wantAPI:  "https://gitlab.example.com/api/v4",
		},
		{
			name:     "scp",
			remote:   "git@gitlab.example.com:group/sub/project.git",
			wantHost: "gitlab.example.com",
			wantPath: "group/sub/project",
			wantAPI:  "https://gitlab.example.com/api/v4",
		},
		{
			name:     "override",
			remote:   "git@gitlab.example.com:group/project.git",
			apiURL:   "https://gitlab.example.com/api/v4",
			wantHost: "gitlab.example.com",
			wantPath: "group/project",
			wantAPI:  "https://gitlab.example.com/api/v4",
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := parseGitLabRemote(tt.remote, tt.apiURL)
			if err != nil {
				t.Fatalf("parseGitLabRemote returned error: %v", err)
			}
			if got.ProjectPath != tt.wantPath {
				t.Fatalf("ProjectPath = %q, want %q", got.ProjectPath, tt.wantPath)
			}
			if got.APIBaseURL != tt.wantAPI {
				t.Fatalf("APIBaseURL = %q, want %q", got.APIBaseURL, tt.wantAPI)
			}
		})
	}
}
