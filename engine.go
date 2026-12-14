package i18n

import (
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"path/filepath"
	"sync"

	goi18n "github.com/nicksnyder/go-i18n/v2/i18n"
	"go.yaml.in/yaml/v3"
	"golang.org/x/text/language"
)

const (
	// maxLangLen bounds the language list handed to the localizer.
	maxLangLen = 1024
	// maxMessageFileBytes bounds one message file; a catalogue is text, so a
	// larger file is a mistake or an attack, not a translation.
	maxMessageFileBytes = 8 << 20
)

// Engine wraps a go-i18n bundle.
type Engine struct {
	mu          sync.RWMutex
	bundle      *goi18n.Bundle
	defaultLang string
	dir         string
	tag         language.Tag
}

// NewEngine creates an Engine from Config.
func NewEngine(cfg Config) (*Engine, error) {
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("i18n config: %w", err)
	}
	tag := language.English
	if cfg.DefaultLang != "" {
		t, err := language.Parse(cfg.DefaultLang)
		if err != nil {
			return nil, fmt.Errorf("i18n default lang %q: %w", cfg.DefaultLang, err)
		}
		tag = t
	}
	bundle, err := loadBundle(cfg.Dir, tag)
	if err != nil {
		return nil, err
	}

	return &Engine{
		bundle:      bundle,
		defaultLang: tag.String(),
		dir:         cfg.Dir,
		tag:         tag,
	}, nil
}

func loadBundle(dir string, tag language.Tag) (*goi18n.Bundle, error) {
	bundle := goi18n.NewBundle(tag)
	bundle.RegisterUnmarshalFunc("json", json.Unmarshal)
	bundle.RegisterUnmarshalFunc("yaml", yaml.Unmarshal)
	bundle.RegisterUnmarshalFunc("yml", yaml.Unmarshal)

	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if ext := filepath.Ext(path); d.IsDir() || (ext != ".json" && ext != ".yaml" && ext != ".yml") {
			return nil
		}
		// Only regular files: a symlink could point outside Dir, and a FIFO or
		// device would block the load forever.
		if !d.Type().IsRegular() {
			return fmt.Errorf("%s is not a regular file", path)
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		if info.Size() > maxMessageFileBytes {
			return fmt.Errorf("%s is larger than %d bytes", path, maxMessageFileBytes)
		}
		_, err = bundle.LoadMessageFile(path)
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("i18n load messages: %w", err)
	}
	return bundle, nil
}

// Reload re-walks the configured message directory and replaces the in-memory
// bundle. Concurrent NewLocalizer callers see either the old or the new bundle;
// when loading fails the old bundle stays in use.
func (e *Engine) Reload(ctx context.Context) error { //nolint:contextcheck // a nil ctx from legacy callers is tolerated and replaced by Background
	if e == nil {
		return fmt.Errorf("i18n: engine is nil")
	}
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	bundle, err := loadBundle(e.dir, e.tag)
	if err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	e.mu.Lock()
	e.bundle = bundle
	e.mu.Unlock()
	return nil
}

// CurrentBundle returns the bundle in use; unlike the Bundle field it is safe
// to call while Reload runs.
func (e *Engine) CurrentBundle() *goi18n.Bundle {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.bundle
}

// NewLocalizer returns a per-request localizer.
//
// lang is untrusted input in practice (an Accept-Language header), so it is cut
// to maxLangLen bytes before it is parsed.
func (e *Engine) NewLocalizer(lang string) *goi18n.Localizer {
	if len(lang) > maxLangLen {
		lang = lang[:maxLangLen]
	}
	e.mu.RLock()
	bundle := e.bundle
	def := e.defaultLang
	e.mu.RUnlock()
	return goi18n.NewLocalizer(bundle, lang, def)
}
