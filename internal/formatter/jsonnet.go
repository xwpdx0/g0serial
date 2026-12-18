package formatter

import (
	"strings"

	"g0serial/internal/escape"
	"g0serial/internal/model"
	"g0serial/internal/spec"
)

func init() { Register(&JSONNet{}) }

// json.net
type JSONNet struct{}

func (*JSONNet) Name() string { return spec.FormatterJsonNet }

func (f *JSONNet) Serialize(node model.Node, opts spec.Options) ([]byte, error) {
	if raw, ok := node.(model.Raw); ok {
		return []byte(raw), nil
	}
	var b strings.Builder
	q := byte('\'')
	indent := 0
	if opts.Minify {
		q = '"'
	}
	writeJSONNode(&b, node, q, opts.UseSimpleType, indent, false)
	return []byte(b.String()), nil
}

func pad(b *strings.Builder, n int) {
	for i := 0; i < n; i++ {
		b.WriteByte(' ')
	}
}

func quoteValue(s string, q byte) string {
	if q == '\'' {
		return "'" + escape.JSONSingleQuoted(s) + "'"
	}
	return `"` + escape.JSONDoubleQuoted(s) + `"`
}

func writeJSONNode(b *strings.Builder, node model.Node, q byte, simple bool, indent int, inline bool) {
	pretty := q == '\''
	switch v := node.(type) {
	case model.Raw:
		b.WriteString(string(v))
	case model.Null:
		b.WriteString("null")
	case model.String:
		b.WriteString(quoteValue(string(v), q))
	case model.Integer:
		b.WriteString(itoa(int64(v)))
	case model.Boolean:
		if v {
			b.WriteString("true")
		} else {
			b.WriteString("false")
		}
	case *model.Object:
		isRoot := indent == 0
		// una linea
		if len(v.Fields) == 0 {
			b.WriteByte('{')
			b.WriteString(quoteValue("$type", q))
			b.WriteByte(':')
			b.WriteString(quoteValue(v.Type.AQN(simple), q))
			b.WriteByte('}')
			return
		}
		b.WriteByte('{')
		if pretty && !inline {
			indent += 4
			b.WriteByte('\n')
			pad(b, indent)
		}
		b.WriteString(quoteValue("$type", q))
		b.WriteByte(':')
		b.WriteString(quoteValue(v.Type.AQN(simple), q))
		// ese espacio
		if pretty && isRoot && !inline {
			b.WriteByte(' ')
		}
		for _, field := range v.Fields {
			b.WriteByte(',')
			if pretty && !inline {
				b.WriteByte('\n')
				pad(b, indent)
			}
			b.WriteString(quoteValue(field.Name, q))
			b.WriteByte(':')
			writeJSONNode(b, field.Value, q, simple, indent, false)
		}
		if pretty && !inline {
			indent -= 4
			b.WriteByte('\n')
			pad(b, indent)
		}
		b.WriteByte('}')
	case *model.Array:
		b.WriteByte('{')
		if pretty && !inline {
			indent += 4
			b.WriteByte('\n')
			pad(b, indent)
		}
		b.WriteString(quoteValue("$type", q))
		b.WriteByte(':')
		b.WriteString(quoteValue(v.Type.AQN(simple), q))
		b.WriteByte(',')
		if pretty && !inline {
			b.WriteByte('\n')
			pad(b, indent)
		}
		b.WriteString(quoteValue("$values", q))
		b.WriteByte(':')
		b.WriteByte('[')
		for i, val := range v.Values {
			if i > 0 {
				b.WriteByte(',')
			}
			writeJSONNode(b, val, q, simple, indent, true)
		}
		b.WriteByte(']')
		if pretty && !inline {
			indent -= 4
			b.WriteByte('\n')
			pad(b, indent)
		}
		b.WriteByte('}')
	}
}

func itoa(n int64) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}
