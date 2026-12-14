package i18n

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/andywang2011/go-i18n/locale"
)

func TestConfigErrorsNameTheProblem(t *testing.T) {
	err := Config{}.Validate()
	if !errors.Is(err, os.ErrInvalid) || !strings.Contains(err.Error(), "dir is required") {
		t.Fatalf("empty dir: %v", err)
	}
	err = Config{Dir: "/definitely/not/here"}.Validate()
	if !errors.Is(err, os.ErrNotExist) || !strings.Contains(err.Error(), "/definitely/not/here") {
		t.Fatalf("missing dir: %v", err)
	}
	f := t.TempDir() + "/file"
	_ = os.WriteFile(f, []byte("x"), 0o600)
	if err := (Config{Dir: f}).Validate(); !errors.Is(err, os.ErrInvalid) || !strings.Contains(err.Error(), "not a directory") {
		t.Fatalf("file as dir: %v", err)
	}
}

func TestCurrentBundleIsSafeDuringReload(t *testing.T) {
	dir := t.TempDir()
	_ = os.WriteFile(dir+"/active.en.json", []byte(`{"hello":"Hello"}`), 0o600)
	e, err := NewEngine(Config{Dir: dir, DefaultLang: "en"})
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(2)
		go func() { defer wg.Done(); _ = e.Reload(context.Background()) }()
		go func() { defer wg.Done(); _ = e.CurrentBundle() }()
	}
	wg.Wait()
	if e.CurrentBundle() == nil {
		t.Fatal("no bundle")
	}
}

func TestAcceptLanguageIsBoundedAndTolerant(t *testing.T) {
	if got := locale.ParseAcceptLanguage("zh_CN,en;q=0.5"); got != "zh" {
		t.Fatalf("underscore tag: %q", got)
	}
	// A megabyte of junk with the supported tag far past the cap must not be parsed.
	huge := strings.Repeat("xx-YY,", 1<<17) + "ja"
	if got := locale.ParseAcceptLanguage(huge); got != locale.DefaultLocale {
		t.Fatalf("oversized header must be cut off, got %q", got)
	}
	if got := locale.ParseAcceptLanguage("ja;q=0.9, ko;q=0.1"); got != "ja" {
		t.Fatalf("normal header broken: %q", got)
	}
}

func TestLoadRefusesNonRegularAndOversizedFiles(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "en.json"), []byte(`{"hi":"Hi"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := NewEngine(Config{Dir: dir, DefaultLang: "en"}); err != nil {
		t.Fatal(err)
	}
	outside := filepath.Join(t.TempDir(), "secret.json")
	_ = os.WriteFile(outside, []byte(`{}`), 0o600)
	if err := os.Symlink(outside, filepath.Join(dir, "link.json")); err == nil {
		if _, err := NewEngine(Config{Dir: dir}); err == nil {
			t.Fatal("a symlinked message file was loaded")
		}
		_ = os.Remove(filepath.Join(dir, "link.json"))
	}
	big := make([]byte, maxMessageFileBytes+1)
	_ = os.WriteFile(filepath.Join(dir, "big.json"), big, 0o600)
	if _, err := NewEngine(Config{Dir: dir}); err == nil {
		t.Fatal("an oversized message file was loaded")
	}
}

func TestReloadKeepsTheOldBundleOnFailure(t *testing.T) {
	dir := t.TempDir()
	_ = os.WriteFile(filepath.Join(dir, "en.json"), []byte(`{"hi":"Hi"}`), 0o600)
	e, err := NewEngine(Config{Dir: dir, DefaultLang: "en"})
	if err != nil {
		t.Fatal(err)
	}
	before := e.CurrentBundle()
	_ = os.WriteFile(filepath.Join(dir, "bad.json"), []byte(`{not json`), 0o600)
	if err := e.Reload(context.Background()); err == nil {
		t.Fatal("expected error")
	}
	if e.CurrentBundle() != before {
		t.Fatal("a failed reload replaced the bundle")
	}
	long := strings.Repeat("en,", 100000)
	_ = e.NewLocalizer(long) // must not parse megabytes
}
