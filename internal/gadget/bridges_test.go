package gadget_test

import (
	"bytes"
	"strings"
	"testing"

	"g0serial/internal/formatter"
	"g0serial/internal/gadget"
	"g0serial/internal/spec"
)

func buildBridge(t *testing.T, name, formatterName string, opts spec.Options) []byte {
	t.Helper()
	g, err := gadget.MustGet(name)
	if err != nil {
		t.Fatal(err)
	}
	node, err := g.Build(formatterName, spec.SplitCommand("cmd /c calc", false), opts)
	if err != nil {
		t.Fatal(err)
	}
	f, err := formatter.MustGet(formatterName)
	if err != nil {
		t.Fatal(err)
	}
	out, err := f.Serialize(node, opts)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func TestWindowsIdentity(t *testing.T) {
	jsonOut := buildBridge(t, "WindowsIdentity", "Json.NET", spec.Options{})
	for _, want := range []string{"System.Security.Principal.WindowsIdentity", "System.Security.ClaimsIdentity.actor"} {
		if !bytes.Contains(jsonOut, []byte(want)) {
			t.Errorf("Json.NET: falta %q", want)
		}
	}
	bf := buildBridge(t, "WindowsIdentity", "BinaryFormatter", spec.Options{})
	if !bytes.Contains(bf, []byte("System.Security.ClaimsIdentity.actor")) {
		t.Error("BinaryFormatter: falta el campo actor")
	}
	soap := buildBridge(t, "WindowsIdentity", "SoapFormatter", spec.Options{})
	if !bytes.Contains(soap, []byte("a1:WindowsIdentity")) {
		t.Error("SoapFormatter: falta WindowsIdentity")
	}
	ndcs := buildBridge(t, "WindowsIdentity", "NetDataContractSerializer", spec.Options{})
	if !bytes.Contains(ndcs, []byte("z:Type")) {
		t.Error("NDCS: falta z:Type")
	}
}

func TestPSObject(t *testing.T) {
	bf := buildBridge(t, "PSObject", "BinaryFormatter", spec.Options{})
	for _, want := range []string{"System.Management.Automation.PSObject", "CliXml", "RunspaceInvoke5", "cmd"} {
		if !bytes.Contains(bf, []byte(want)) {
			t.Errorf("BinaryFormatter: falta %q", want)
		}
	}
	los := buildBridge(t, "PSObject", "LosFormatter", spec.Options{})
	if !bytes.HasPrefix(los, []byte("/wEy")) {
		t.Errorf("LosFormatter: prefijo incorrecto: %.8s", los)
	}
	soap := buildBridge(t, "PSObject", "SoapFormatter", spec.Options{})
	if !strings.Contains(string(soap), "a1:PSObject") {
		t.Error("SoapFormatter: falta PSObject")
	}
}
