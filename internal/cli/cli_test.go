package cli_test

import (
	"bytes"
	"encoding/base64"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"g0serial/internal/cli"
)

func run(t *testing.T, args ...string) (string, string, int) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	code := cli.Run(args, &stdout, &stderr)
	return stdout.String(), stderr.String(), code
}

func TestGenerateRaw(t *testing.T) {
	out, errOut, code := run(t, "-g", "ObjectDataProvider", "-f", "Json.NET", "-c", "calc")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	if !strings.Contains(out, "MethodName':'Start'") {
		t.Errorf("unexpected payload:\n%s", out)
	}
}

func TestGenerateBase64(t *testing.T) {
	out, errOut, code := run(t, "-g", "ObjectDataProvider", "-f", "Json.NET", "-c", "calc", "-o", "base64")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	decoded, err := base64.StdEncoding.DecodeString(strings.TrimSpace(out))
	if err != nil {
		t.Fatalf("invalid base64: %v", err)
	}
	if !bytes.Contains(decoded, []byte("ObjectDataProvider")) {
		t.Errorf("decoded payload missing gadget:\n%s", decoded)
	}
}

func TestHexOutput(t *testing.T) {
	out, errOut, code := run(t, "-g", "ObjectDataProvider", "-f", "Json.NET", "-c", "calc", "--output", "hex")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	if !strings.HasPrefix(strings.TrimSpace(out), "7b0a20") {
		t.Errorf("unexpected hex: %s", out[:min(len(out), 20)])
	}
}

func TestOutputPath(t *testing.T) {
	path := filepath.Join(t.TempDir(), "payload.txt")
	_, errOut, code := run(t, "-g", "ObjectDataProvider", "-f", "Json.NET", "-c", "calc", "--outputpath", path)
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(data, []byte("ObjectDataProvider")) {
		t.Errorf("file missing payload:\n%s", data)
	}
}

func TestBinaryFormatterAndLosFormatter(t *testing.T) {
	for _, f := range []string{"BinaryFormatter", "LosFormatter"} {
		out, errOut, code := run(t, "-g", "TextFormattingRunProperties", "-f", f, "-c", "cmd /c calc", "-o", "base64")
		if code != 0 {
			t.Fatalf("%s: exit %d: %s", f, code, errOut)
		}
		decoded, err := base64.StdEncoding.DecodeString(strings.TrimSpace(out))
		if err != nil {
			t.Fatalf("%s: invalid base64: %v", f, err)
		}
		if f == "LosFormatter" {
			// doble base64
			decoded, err = base64.StdEncoding.DecodeString(strings.TrimSpace(string(decoded)))
			if err != nil {
				t.Fatalf("LosFormatter: invalid inner base64: %v", err)
			}
		}
		if len(decoded) < 50 {
			t.Errorf("%s: payload too short: %d bytes", f, len(decoded))
		}
		if !bytes.Contains(decoded, []byte("ForegroundBrush")) {
			t.Errorf("%s: missing gadget field in stream", f)
		}
	}
}

func TestUnknownGadget(t *testing.T) {
	_, errOut, code := run(t, "-g", "Nope", "-f", "Json.NET", "-c", "calc")
	if code == 0 {
		t.Fatal("expected non-zero exit")
	}
	if !strings.Contains(errOut, "unknown gadget") {
		t.Errorf("unexpected error: %s", errOut)
	}
}

func TestUnsupportedFormatter(t *testing.T) {
	_, errOut, code := run(t, "-g", "TextFormattingRunProperties", "-f", "FastJson", "-c", "calc")
	if code == 0 {
		t.Fatal("expected non-zero exit")
	}
	if !strings.Contains(errOut, "does not support") {
		t.Errorf("unexpected error: %s", errOut)
	}
}

func TestSearchFormatter(t *testing.T) {
	out, errOut, code := run(t, "--sf", "BinaryFormatter")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	for _, name := range []string{"TextFormattingRunProperties", "TypeConfuseDelegate"} {
		if !strings.Contains(out, name) {
			t.Errorf("missing %s in search results:\n%s", name, out)
		}
	}
	if strings.Contains(out, "ObjectDataProvider") {
		t.Errorf("ObjectDataProvider should not support BinaryFormatter:\n%s", out)
	}
}

func TestRunAllFormatters(t *testing.T) {
	out, errOut, code := run(t, "--raf", "-f", "LosFormatter", "-c", "calc")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	if !strings.Contains(out, "=== TextFormattingRunProperties") || !strings.Contains(out, "=== TypeConfuseDelegate") {
		t.Errorf("missing gadgets in run-all output:\n%s", out)
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
