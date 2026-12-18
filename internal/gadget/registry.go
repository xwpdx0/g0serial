// gadgets
package gadget

import (
	"fmt"
	"sort"
	"strings"

	"g0serial/internal/model"
	"g0serial/internal/spec"
)

// un gadget
type Gadget interface {
	Name() string
	SupportedFormatters() []string
	Build(formatterName string, cmd spec.Command, opts spec.Options) (model.Node, error)
}

var registry = make(map[string]Gadget)

// registrar
func Register(g Gadget) {
	registry[strings.ToLower(g.Name())] = g
}

// buscar
func Get(name string) (Gadget, bool) {
	key := strings.ToLower(strings.ReplaceAll(strings.TrimSpace(name), " ", ""))
	if g, ok := registry[key]; ok {
		return g, true
	}
	for k, g := range registry {
		if strings.ReplaceAll(k, " ", "") == key {
			return g, true
		}
	}
	return nil, false
}

// nombres
func Names() []string {
	out := make([]string, 0, len(registry))
	for _, g := range registry {
		out = append(out, g.Name())
	}
	sort.Strings(out)
	return out
}

// get con error
func MustGet(name string) (Gadget, error) {
	g, ok := Get(name)
	if !ok {
		return nil, fmt.Errorf("unknown gadget %q (available: %s)", name, strings.Join(Names(), ", "))
	}
	return g, nil
}

// soporta
func Supports(g Gadget, name string) bool {
	key := strings.ToLower(strings.ReplaceAll(name, " ", ""))
	for _, f := range g.SupportedFormatters() {
		if strings.ToLower(strings.ReplaceAll(f, " ", "")) == key {
			return true
		}
	}
	return false
}
