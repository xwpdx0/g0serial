package gadget_test

import (
	"bytes"
	"testing"

	"g0serial/internal/spec"
)

func TestRolePrincipal(t *testing.T) {
	for _, f := range []string{"BinaryFormatter", "Json.NET", "SoapFormatter"} {
		out := buildBridge(t, "RolePrincipal", f, spec.Options{})
		if !bytes.Contains(out, []byte("RolePrincipal")) {
			t.Errorf("%s: falta RolePrincipal", f)
		}
		if !bytes.Contains(out, []byte("System.Security.ClaimsPrincipal.Identities")) {
			t.Errorf("%s: falta el campo de identidades", f)
		}
	}
}

func TestWindowsClaimsIdentityVariants(t *testing.T) {
	fields := map[int]string{1: "_actor", 2: "System.Security.ClaimsIdentity.actor", 3: "System.Security.ClaimsIdentity.bootstrapContext"}
	for variant, field := range fields {
		out := buildBridge(t, "WindowsClaimsIdentity", "Json.NET", spec.Options{Variant: variant})
		if !bytes.Contains(out, []byte(field)) {
			t.Errorf("variant %d: falta %q", variant, field)
		}
		if !bytes.Contains(out, []byte("WindowsClaimsIdentity")) {
			t.Errorf("variant %d: falta el tipo", variant)
		}
	}
}

func TestAxHostState(t *testing.T) {
	bf := buildBridge(t, "AxHostState", "BinaryFormatter", spec.Options{})
	for _, want := range []string{"AxHost+State", "PropertyBagBinary", "System.Windows.Forms"} {
		if !bytes.Contains(bf, []byte(want)) {
			t.Errorf("BinaryFormatter: falta %q", want)
		}
	}
	los := buildBridge(t, "AxHostState", "LosFormatter", spec.Options{})
	if !bytes.HasPrefix(los, []byte("/wEy")) {
		t.Errorf("prefijo LosFormatter incorrecto: %.8s", los)
	}
	ndcs := buildBridge(t, "AxHostState", "NetDataContractSerializer", spec.Options{})
	if !bytes.Contains(ndcs, []byte("System.Byte[]")) {
		t.Error("NDCS: falta el array de bytes")
	}
}
