package gadget

import (
	"fmt"

	"g0serial/internal/escape"
	"g0serial/internal/model"
	"g0serial/internal/spec"
)

func init() { Register(&TextFormattingRunProperties{}) }

const tfrpType = "Microsoft.VisualStudio.Text.Formatting.TextFormattingRunProperties, Microsoft.PowerShell.Editor, Version=3.0.0.0, Culture=neutral, PublicKeyToken=31bf3856ad364e35"

// xaml en una propiedad
type TextFormattingRunProperties struct{}

func (*TextFormattingRunProperties) Name() string { return "TextFormattingRunProperties" }

func (*TextFormattingRunProperties) SupportedFormatters() []string {
	return []string{
		spec.FormatterJsonNet,
		spec.FormatterBinaryFormatter,
		spec.FormatterLosFormatter,
	}
}

func (g *TextFormattingRunProperties) Build(formatter string, cmd spec.Command, opts spec.Options) (model.Node, error) {
	return BuildXAMLNode(xamlFragment(cmd), formatter, opts)
}

// xaml ya hecho
func BuildXAMLNode(xaml string, formatter string, opts spec.Options) (model.Node, error) {
	if opts.Minify {
		xaml = escape.MinifyXML(xaml)
	}

	switch formatter {
	case spec.FormatterBinaryFormatter, spec.FormatterLosFormatter:
		return &model.Object{
			Type: model.ParseTypeRef(tfrpType),
			Fields: []model.Field{
				{Name: "ForegroundBrush", Value: model.String(xaml)},
			},
		}, nil
	case spec.FormatterJsonNet:
		t := `{
    '$type':'` + tfrpType + `',
    'ForegroundBrush':'` + escape.JSONSingleQuoted(xaml) + `'
}`
		return renderRaw(t, opts, false), nil
	default:
		return nil, fmt.Errorf("TextFormattingRunProperties does not support formatter %q yet", formatter)
	}
}
