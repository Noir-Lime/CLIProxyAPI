package config

import (
	"os"
	"path/filepath"
	"testing"

	"gopkg.in/yaml.v3"
)

// The proxy loads defaults before decoding; direct SDK YAML decoding still uses the Go zero value.
func TestLoadClaudeCommentaryV8(t *testing.T) {
	for _, tc := range []struct {
		name, setting string
		want          bool
	}{
		{"omitted", "", true},
		{"enabled", "client: {claude: {show-codex-commentary: true}}\n", true},
		{"disabled", "client: {claude: {show-codex-commentary: false}}\n", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "config.yaml")
			if err := os.WriteFile(path, []byte("config-version: 8\n"+tc.setting), 0o600); err != nil {
				t.Fatal(err)
			}
			cfg, err := LoadConfig(path)
			if err != nil {
				t.Fatal(err)
			}
			if cfg.Client.Claude.ShowCodexCommentary != tc.want {
				t.Fatalf("loaded commentary = %t, want %t", cfg.Client.Claude.ShowCodexCommentary, tc.want)
			}
			// Include adding an opt-out to a file with no client section.
			for _, want := range []bool{tc.want, !tc.want} {
				cfg.Client.Claude.ShowCodexCommentary = want
				if errSave := SaveConfigPreserveComments(path, cfg); errSave != nil {
					t.Fatal(errSave)
				}
				cfg, err = LoadConfig(path)
				if err != nil {
					t.Fatal(err)
				}
				if cfg.Client.Claude.ShowCodexCommentary != want {
					t.Fatalf("reloaded commentary = %t, want %t", cfg.Client.Claude.ShowCodexCommentary, want)
				}
			}
		})
	}
}

func TestClaudeCommentaryConfigV8(t *testing.T) {
	for _, test := range []struct {
		name string
		yaml string
		want bool
	}{
		{"default", "config-version: 8\n", false},
		{"enabled", "config-version: 8\nclient:\n  claude:\n    show-codex-commentary: true\n", true},
		{"disabled", "config-version: 8\nclient:\n  claude:\n    show-codex-commentary: false\n", false},
	} {
		t.Run(test.name, func(t *testing.T) {
			if errValidate := ValidateV8Config([]byte(test.yaml)); errValidate != nil {
				t.Fatalf("ValidateV8Config: %v", errValidate)
			}
			var cfg Config
			if err := yaml.Unmarshal([]byte(test.yaml), &cfg); err != nil {
				t.Fatal(err)
			}
			if cfg.Client.Claude.ShowCodexCommentary != test.want {
				t.Fatalf("show-codex-commentary = %v, want %v", cfg.Client.Claude.ShowCodexCommentary, test.want)
			}
			encoded, err := yaml.Marshal(&cfg)
			if err != nil {
				t.Fatal(err)
			}
			var roundTrip Config
			if err := yaml.Unmarshal(encoded, &roundTrip); err != nil {
				t.Fatal(err)
			}
			if roundTrip.Client.Claude.ShowCodexCommentary != test.want {
				t.Fatal("commentary setting lost in config round-trip")
			}
		})
	}
}
