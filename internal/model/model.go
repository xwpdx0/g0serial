// modelo
package model

import "strings"

// tipo
type TypeRef struct {
	Name           string
	Assembly       string
	Version        string
	Culture        string
	PublicKeyToken string
}

// nombre completo
func (t TypeRef) AQN(simple bool) string {
	if t.Assembly == "" {
		return t.Name
	}
	if simple {
		return t.Name + ", " + t.Assembly
	}
	s := t.Name + ", " + t.Assembly
	if t.Version != "" {
		s += ", Version=" + t.Version
	}
	if t.Culture != "" {
		s += ", Culture=" + t.Culture
	}
	if t.PublicKeyToken != "" {
		s += ", PublicKeyToken=" + t.PublicKeyToken
	}
	return s
}

// ensamblado
func (t TypeRef) AssemblyFullName() string {
	if t.Assembly == "" {
		return "mscorlib"
	}
	s := t.Assembly
	if t.Version != "" {
		s += ", Version=" + t.Version
	}
	if t.Culture != "" {
		s += ", Culture=" + t.Culture
	}
	if t.PublicKeyToken != "" {
		s += ", PublicKeyToken=" + t.PublicKeyToken
	}
	return s
}

// separar
func ParseTypeRef(s string) TypeRef {
	parts := strings.Split(s, ",")
	t := TypeRef{Name: strings.TrimSpace(parts[0])}
	if len(parts) > 1 {
		t.Assembly = strings.TrimSpace(parts[1])
	}
	for _, p := range parts[2:] {
		p = strings.TrimSpace(p)
		switch {
		case strings.HasPrefix(p, "Version="):
			t.Version = strings.TrimPrefix(p, "Version=")
		case strings.HasPrefix(p, "Culture="):
			t.Culture = strings.TrimPrefix(p, "Culture=")
		case strings.HasPrefix(p, "PublicKeyToken="):
			t.PublicKeyToken = strings.TrimPrefix(p, "PublicKeyToken=")
		}
	}
	return t
}

// nodo
type Node interface{ isNode() }

// objeto
type Object struct {
	Type   TypeRef
	Fields []Field
}

func (*Object) isNode() {}

// campo
type Field struct {
	Name  string
	Value Node
}

// array
type Array struct {
	Type   TypeRef
	Values []Node
}

func (*Array) isNode() {}

// string
type String string

func (String) isNode() {}

// int
type Integer int64

func (Integer) isNode() {}

// bool
type Boolean bool

func (Boolean) isNode() {}

// null
type Null struct{}

func (Null) isNode() {}

// raw
type Raw string

func (Raw) isNode() {}

// bytes
type Bytes []byte

func (Bytes) isNode() {}
