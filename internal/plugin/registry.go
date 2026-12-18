// plugins
package plugin

import (
	"fmt"
	"sort"
	"strings"

	"g0serial/internal/spec"
)

// un plugin
type Plugin interface {
	Name() string
	Description() string
	Help() string
	Build(args []string, opts spec.Options) ([]byte, error)
}

var registry = make(map[string]Plugin)

// registrar
func Register(p Plugin) { registry[strings.ToLower(p.Name())] = p }

// buscar
func Get(name string) (Plugin, bool) {
	p, ok := registry[strings.ToLower(strings.TrimSpace(name))]
	return p, ok
}

// nombres
func Names() []string {
	out := make([]string, 0, len(registry))
	for _, p := range registry {
		out = append(out, p.Name())
	}
	sort.Strings(out)
	return out
}

// get con error
func MustGet(name string) (Plugin, error) {
	p, ok := Get(name)
	if !ok {
		return nil, fmt.Errorf("unknown plugin %q (available: %s)", name, strings.Join(Names(), ", "))
	}
	return p, nil
}
