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

// Engine wraps a go-i18n bundle.
type Engine struct {
	mu sync.RWMutex
	// Bundle is the current message bundle. Reload replaces it under a lock
	// that direct readers of this field do not take, so read it only before
	// calling Reload concurrently, or better, use NewLocalizer / CurrentBundle.
	Bundle      *goi18n.Bundle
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
		Bundle:      bundle,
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
		_, err = bundle.LoadMessageFile(path)
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("i18n load messages: %w", err)
	}
	return bundle, nil
}

// Reload re-walks the configured message directory and replaces the in-memory
// bundle. Concurrent NewLocalizer callers see either the old or new bundle;
// an optional lock serializes Reload against itself.
func (e *Engine) Reload(ctx context.Context) error {
	if e == nil {
		return fmt.Errorf("i18n: engine is nil")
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
	e.Bundle = bundle
	e.mu.Unlock()
	return nil
}

// CurrentBundle returns the bundle in use; unlike the Bundle field it is safe
// to call while Reload runs.
func (e *Engine) CurrentBundle() *goi18n.Bundle {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.Bundle
}

// NewLocalizer returns a per-request localizer.
func (e *Engine) NewLocalizer(lang string) *goi18n.Localizer {
	e.mu.RLock()
	bundle := e.Bundle
	def := e.defaultLang
	e.mu.RUnlock()
	return goi18n.NewLocalizer(bundle, lang, def)
}
