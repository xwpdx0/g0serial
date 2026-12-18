// formatter
package formatter

import (
	"fmt"
	"sort"
	"strings"

	"g0serial/internal/model"
	"g0serial/internal/spec"
)

// un formatter
type Formatter interface {
	Name() string
	Serialize(node model.Node, opts spec.Options) ([]byte, error)
}

var registry = make(map[string]Formatter)

// registrar
func Register(f Formatter) {
	registry[strings.ToLower(f.Name())] = f
}

// buscar
func Get(name string) (Formatter, bool) {
	key := strings.ToLower(strings.ReplaceAll(strings.TrimSpace(name), " ", ""))
	if f, ok := registry[key]; ok {
		return f, true
	}
	for k, f := range registry {
		if strings.ReplaceAll(k, " ", "") == key {
			return f, true
		}
	}
	return nil, false
}

// nombres
func Names() []string {
	out := make([]string, 0, len(registry))
	for _, f := range registry {
		out = append(out, f.Name())
	}
	sort.Strings(out)
	return out
}

// get con error
func MustGet(name string) (Formatter, error) {
	f, ok := Get(name)
	if !ok {
		return nil, fmt.Errorf("unknown formatter %q (available: %s)", name, strings.Join(Names(), ", "))
	}
	return f, nil
}
