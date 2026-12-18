package gadget_test

import (
	"bytes"
	"testing"

	"g0serial/internal/spec"
)

func TestActivitySurrogateDisableTypeCheck(t *testing.T) {
	bf := buildBridge(t, "ActivitySurrogateDisableTypeCheck", "BinaryFormatter", spec.Options{})
	for _, want := range []string{"disableActivitySurrogateSelectorTypeCheck", "AppSettings", "ObjectDataProvider", "GetField"} {
		if !bytes.Contains(bf, []byte(want)) {
			t.Errorf("variant 1: falta %q", want)
		}
	}

	los := buildBridge(t, "ActivitySurrogateDisableTypeCheck", "LosFormatter", spec.Options{})
	if !bytes.HasPrefix(los, []byte("/wEy")) {
		t.Errorf("prefijo LosFormatter incorrecto: %.8s", los)
	}

	v2 := buildBridge(t, "ActivitySurrogateDisableTypeCheck", "BinaryFormatter", spec.Options{Variant: 2})
	if !bytes.Contains(v2, []byte("ForegroundBrush")) {
		t.Error("variant 2: falta ForegroundBrush")
	}

	soap := buildBridge(t, "ActivitySurrogateDisableTypeCheck", "SoapFormatter", spec.Options{Variant: 2})
	if !bytes.Contains(soap, []byte("TextFormattingRunProperties")) {
		t.Error("Soap: falta el tipo")
	}
}
