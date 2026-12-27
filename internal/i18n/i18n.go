// Package i18n provides a simple runtime-switchable translation catalog.
package i18n

import (
	"fmt"
	"sync"
)

// Language describes an available UI language.
type Language struct {
	Code string
	Name string
}

// Supported lists the languages available in the language selector.
var Supported = []Language{
	{"it", "Italiano"},
	{"en", "English"},
	{"es", "Español"},
	{"fr", "Français"},
	{"de", "Deutsch"},
}

var (
	mu   sync.RWMutex
	lang = "it"
)

// Set changes the active language; unknown codes fall back to Italian.
func Set(code string) {
	mu.Lock()
	defer mu.Unlock()
	if _, ok := catalog[code]; ok {
		lang = code
	} else {
		lang = "it"
	}
}

// Current returns the active language code.
func Current() string {
	mu.RLock()
	defer mu.RUnlock()
	return lang
}

// T translates a key and optionally formats it with args.
func T(key string, args ...any) string {
	mu.RLock()
	cur := lang
	mu.RUnlock()

	s, ok := catalog[cur][key]
	if !ok {
		s, ok = catalog["en"][key]
	}
	if !ok {
		s, ok = catalog["it"][key]
	}
	if !ok {
		s = key
	}
	if len(args) > 0 {
		return fmt.Sprintf(s, args...)
	}
	return s
}
