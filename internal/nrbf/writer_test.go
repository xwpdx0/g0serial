package nrbf_test

import (
	"encoding/base64"
	"encoding/hex"
	"strings"
	"testing"

	"g0serial/internal/model"
	"g0serial/internal/nrbf"
)

// payload de ejemplo
const referenceLos = "/wEytAEAAQAAAP////8BAAAAAAAAAAwCAAAATkxvc0Zvcm1hdHRlckRlc2VyaWFsaXplLCBWZXJzaW9uPTEuMC4wLjAsIEN1bHR1cmU9bmV1dHJhbCwgUHVibGljS2V5VG9rZW49bnVsbAUBAAAAJkxvc0Zvcm1hdHRlckRlc2VyaWFsaXplLlByb2dyYW0rUGVyc29uAgAAAARuYW1lA2FnZQEACAIAAAAGAwAAAARqYWNrDwAAAAs="

const referenceStreamHex = "0001000000ffffffff01000000000000000c020000004e4c6f73466f726d6174746572446573657269616c697a652c2056657273696f6e3d312e302e302e302c2043756c747572653d6e65757472616c2c205075626c69634b6579546f6b656e3d6e756c6c0501000000264c6f73466f726d6174746572446573657269616c697a652e50726f6772616d2b506572736f6e02000000046e616d6503616765010008020000000603000000046a61636b0f0000000b"

func referenceObject() *model.Object {
	return &model.Object{
		Type: model.TypeRef{
			Name:     "LosFormatterDeserialize.Program+Person",
			Assembly: "LosFormatterDeserialize, Version=1.0.0.0, Culture=neutral, PublicKeyToken=null",
		},
		Fields: []model.Field{
			{Name: "name", Value: model.String("jack")},
			{Name: "age", Value: model.Integer(15)},
		},
	}
}

func TestWriterMatchesReferenceStream(t *testing.T) {
	got, err := nrbf.Encode(referenceObject())
	if err != nil {
		t.Fatal(err)
	}
	want, err := hex.DecodeString(referenceStreamHex)
	if err != nil {
		t.Fatal(err)
	}
	if !equal(got, want) {
		t.Errorf("stream mismatch\ngot:  %s\nwant: %s", hex.EncodeToString(got), hex.EncodeToString(want))
	}
}

func TestLosFormatterWrapper(t *testing.T) {
	stream, err := nrbf.Encode(referenceObject())
	if err != nil {
		t.Fatal(err)
	}
	var out []byte
	out = append(out, 0xff, 0x01, 0x32)
	out = append(out, nrbf.Encode7bit(len(stream))...)
	out = append(out, stream...)
	got := base64.StdEncoding.EncodeToString(out)
	// por si tiene espacios
	if strings.TrimSpace(got) != strings.TrimSpace(referenceLos) {
		t.Errorf("LosFormatter mismatch\ngot:  %s\nwant: %s", got, referenceLos)
	}
}

func equal(a, b []byte) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
