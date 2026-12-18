package formatter

import (
	"g0serial/internal/model"
	"g0serial/internal/nrbf"
	"g0serial/internal/spec"
)

func init() { Register(&BinaryFormatter{}) }

// nrbf
type BinaryFormatter struct{}

func (*BinaryFormatter) Name() string { return spec.FormatterBinaryFormatter }

func (*BinaryFormatter) Serialize(node model.Node, opts spec.Options) ([]byte, error) {
	return nrbf.Encode(node)
}
