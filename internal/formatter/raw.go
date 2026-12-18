package formatter

import (
	"fmt"

	"g0serial/internal/model"
	"g0serial/internal/spec"
)

// plantillas
type RawFormatter struct {
	name string
}

func (*RawFormatter) serialize(node model.Node) ([]byte, error) {
	raw, ok := node.(model.Raw)
	if !ok {
		return nil, fmt.Errorf("formatter expects a pre-rendered template, got %T", node)
	}
	return []byte(raw), nil
}

func init() {
	for _, name := range []string{
		spec.FormatterFastJson,
		spec.FormatterJavaScriptSerializer,
		spec.FormatterXmlSerializer,
		spec.FormatterDataContract,
		spec.FormatterYamlDotNet,
		spec.FormatterXaml,
		spec.FormatterSoapFormatter,
		spec.FormatterNetDataContractSerializer,
	} {
		Register(&RawFormatter{name: name})
	}
}

func (f *RawFormatter) Name() string { return f.name }

func (f *RawFormatter) Serialize(node model.Node, opts spec.Options) ([]byte, error) {
	return f.serialize(node)
}
