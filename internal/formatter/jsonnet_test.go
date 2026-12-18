package formatter_test

import (
	"strings"
	"testing"

	"g0serial/internal/formatter"
	"g0serial/internal/gadget"
	"g0serial/internal/spec"
)

func generate(t *testing.T, gadgetName, formatterName, command string, raw bool, opts spec.Options) string {
	t.Helper()
	g, err := gadget.MustGet(gadgetName)
	if err != nil {
		t.Fatal(err)
	}
	f, err := formatter.MustGet(formatterName)
	if err != nil {
		t.Fatal(err)
	}
	node, err := g.Build(f.Name(), spec.SplitCommand(command, raw), opts)
	if err != nil {
		t.Fatal(err)
	}
	out, err := f.Serialize(node, opts)
	if err != nil {
		t.Fatal(err)
	}
	return string(out)
}

// texto de referencia
func TestObjectDataProviderJSONNetParity(t *testing.T) {
	want := `{
    '$type':'System.Windows.Data.ObjectDataProvider, PresentationFramework, Version=4.0.0.0, Culture=neutral, PublicKeyToken=31bf3856ad364e35' ,
    'MethodName':'Start',
    'MethodParameters':{
        '$type':'System.Collections.ArrayList, mscorlib, Version=4.0.0.0, Culture=neutral, PublicKeyToken=b77a5c561934e089',
        '$values':['calc']
    },
    'ObjectInstance':{'$type':'System.Diagnostics.Process, System, Version=4.0.0.0, Culture=neutral, PublicKeyToken=b77a5c561934e089'}
}`
	got := generate(t, "ObjectDataProvider", "Json.NET", "calc", false, spec.Options{})
	if got != want {
		t.Errorf("payload mismatch\ngot:\n%s\nwant:\n%s", got, want)
	}
}

func TestObjectDataProviderJSONNetWithArguments(t *testing.T) {
	got := generate(t, "ObjectDataProvider", "Json.NET", "cmd /c calc", false, spec.Options{})
	if !strings.Contains(got, `'$values':['cmd','/c calc']`) {
		t.Errorf("arguments were not split correctly:\n%s", got)
	}
}

func TestObjectDataProviderJSONNetMinifyUST(t *testing.T) {
	want := `{"$type":"System.Windows.Data.ObjectDataProvider, PresentationFramework","MethodName":"Start","MethodParameters":{"$type":"System.Collections.ArrayList, mscorlib","$values":["cmd","/c calc"]},"ObjectInstance":{"$type":"System.Diagnostics.Process, System"}}`
	got := generate(t, "ObjectDataProvider", "Json.NET", "cmd /c calc", false, spec.Options{Minify: true, UseSimpleType: true})
	if got != want {
		t.Errorf("minified payload mismatch\ngot:  %s\nwant: %s", got, want)
	}
}

func TestTextFormattingRunPropertiesJSONNet(t *testing.T) {
	got := generate(t, "TextFormattingRunProperties", "Json.NET", "calc", false, spec.Options{})
	if !strings.Contains(got, "Microsoft.VisualStudio.Text.Formatting.TextFormattingRunProperties") {
		t.Errorf("missing TFRP type:\n%s", got)
	}
	if !strings.Contains(got, "ForegroundBrush") {
		t.Errorf("missing ForegroundBrush:\n%s", got)
	}
}
