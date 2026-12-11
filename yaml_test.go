package i18n_test

import (
	"os"
	"path/filepath"
	"testing"

	i18n "github.com/andywang2011/go-i18n"
	goi18n "github.com/nicksnyder/go-i18n/v2/i18n"
)

// I18-002: Config.Dir promises JSON and YAML.
func TestEngineLoadsYAML(t *testing.T) {
	dir := t.TempDir()
	for name, body := range map[string]string{"en.yaml": "hello:\n  other: world\n", "fr.yml": "hello:\n  other: monde\n"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	eng, err := i18n.NewEngine(i18n.Config{Dir: dir, DefaultLang: "en"})
	if err != nil {
		t.Fatal(err)
	}
	for lang, want := range map[string]string{"en": "world", "fr": "monde"} {
		got, err := eng.NewLocalizer(lang).Localize(&goi18n.LocalizeConfig{MessageID: "hello"})
		if err != nil || got != want {
			t.Fatalf("%s: %q %v", lang, got, err)
		}
	}
}
