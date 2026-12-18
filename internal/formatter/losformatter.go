package formatter

import (
	"encoding/base64"

	"g0serial/internal/model"
	"g0serial/internal/nrbf"
	"g0serial/internal/spec"
)

func init() { Register(&LosFormatter{}) }

// envoltura
type LosFormatter struct{}

func (*LosFormatter) Name() string { return spec.FormatterLosFormatter }

func (*LosFormatter) Serialize(node model.Node, opts spec.Options) ([]byte, error) {
	stream, err := nrbf.Encode(node)
	if err != nil {
		return nil, err
	}
	out := []byte{0xff, 0x01, 0x32}
	out = append(out, nrbf.Encode7bit(len(stream))...)
	out = append(out, stream...)
	return []byte(base64.StdEncoding.EncodeToString(out)), nil
}
