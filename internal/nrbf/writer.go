// formato binario
package nrbf

import (
	"bytes"
	"encoding/binary"
	"fmt"

	"g0serial/internal/model"
)

const (
	recordSerializedStreamHeader   = 0
	recordClassWithID              = 1
	recordClassWithMembersAndTypes = 5
	recordBinaryObjectString       = 6
	recordMemberPrimitiveTyped     = 8
	recordMemberReference          = 9
	recordObjectNull               = 10
	recordMessageEnd               = 11
	recordBinaryLibrary            = 12
	recordArraySingleObject        = 16
	recordArraySingleString        = 17
)

const (
	binaryTypePrimitive      = 0
	binaryTypeString         = 1
	binaryTypeObject         = 2
	binaryTypeSystemClass    = 3
	binaryTypeClass          = 4
	binaryTypeObjectArray    = 5
	binaryTypeStringArray    = 6
	binaryTypePrimitiveArray = 7
)

const (
	primitiveBoolean = 1
	primitiveByte    = 2
	primitiveChar    = 3
	primitiveInt32   = 8
	primitiveInt64   = 9
)

// buffer
type Writer struct {
	buf     bytes.Buffer
	nextID  int32
	libIDs  map[string]int32
	strings map[string]int32
}

// root es 1
func New() *Writer {
	w := &Writer{
		nextID:  2,
		libIDs:  make(map[string]int32),
		strings: make(map[string]int32),
	}
	w.writeHeader()
	return w
}

func (w *Writer) writeHeader() {
	w.buf.WriteByte(recordSerializedStreamHeader)
	w.int32(1)  // RootId
	w.int32(-1) // HeaderId
	w.int32(1)  // MajorVersion
	w.int32(0)  // MinorVersion
}

// bytes finales
func (w *Writer) Bytes() []byte {
	out := append([]byte(nil), w.buf.Bytes()...)
	out = append(out, recordMessageEnd)
	return out
}

func (w *Writer) int32(v int32) {
	var b [4]byte
	binary.LittleEndian.PutUint32(b[:], uint32(v))
	w.buf.Write(b[:])
}

func (w *Writer) int64(v int64) {
	var b [8]byte
	binary.LittleEndian.PutUint64(b[:], uint64(v))
	w.buf.Write(b[:])
}

// 7 bits
func encode7bit(v int) []byte {
	n := uint32(v)
	var out []byte
	for n >= 0x80 {
		out = append(out, byte(n&0x7f)|0x80)
		n >>= 7
	}
	return append(out, byte(n))
}

func (w *Writer) lengthString(s string) {
	w.buf.Write(encode7bit(len(s)))
	w.buf.WriteString(s)
}

func (w *Writer) library(assembly string) int32 {
	if id, ok := w.libIDs[assembly]; ok {
		return id
	}
	id := w.nextID
	w.nextID++
	w.libIDs[assembly] = id
	w.buf.WriteByte(recordBinaryLibrary)
	w.int32(id)
	w.lengthString(assembly)
	return id
}

// root
func (w *Writer) Write(node model.Node) error {
	return w.writeValue(node, 1, true)
}

// un valor
func (w *Writer) writeValue(node model.Node, id int32, typed bool) error {
	switch v := node.(type) {
	case model.Null:
		w.buf.WriteByte(recordObjectNull)
		return nil
	case model.String:
		return w.writeString(string(v), id)
	case model.Integer:
		if typed {
			w.buf.WriteByte(recordMemberPrimitiveTyped)
			w.buf.WriteByte(primitiveInt32)
		}
		w.int32(int32(v))
		return nil
	case model.Boolean:
		if typed {
			w.buf.WriteByte(recordMemberPrimitiveTyped)
			w.buf.WriteByte(primitiveBoolean)
		}
		if v {
			w.buf.WriteByte(1)
		} else {
			w.buf.WriteByte(0)
		}
		return nil
	case *model.Object:
		return w.writeClass(v, id)
	case *model.Array:
		return w.writeArray(v, id)
	default:
		return fmt.Errorf("nrbf: unsupported node %T", node)
	}
}

func (w *Writer) writeString(s string, id int32) error {
	if prev, ok := w.strings[s]; ok {
		w.buf.WriteByte(recordMemberReference)
		w.int32(prev)
		return nil
	}
	w.strings[s] = id
	w.buf.WriteByte(recordBinaryObjectString)
	w.int32(id)
	w.lengthString(s)
	return nil
}

func (w *Writer) writeClass(obj *model.Object, id int32) error {
	assembly := obj.Type.AssemblyFullName()
	// libreria primero
	w.library(assembly)
	for _, field := range obj.Fields {
		if child, ok := field.Value.(*model.Object); ok {
			w.library(child.Type.AssemblyFullName())
		}
	}
	libID := w.libIDs[assembly]

	w.buf.WriteByte(recordClassWithMembersAndTypes)
	w.int32(id)
	w.lengthString(obj.Type.Name)
	w.int32(int32(len(obj.Fields)))
	for _, field := range obj.Fields {
		w.lengthString(field.Name)
	}
	for _, field := range obj.Fields {
		bt, info, err := w.memberType(field.Value, assembly)
		if err != nil {
			return err
		}
		w.buf.WriteByte(bt)
		if info != nil {
			w.buf.Write(info)
		}
	}
	w.int32(libID)

	for _, field := range obj.Fields {
		childID := w.nextID
		if isReferenceable(field.Value) {
			w.nextID++
		}
		if err := w.writeValue(field.Value, childID, false); err != nil {
			return err
		}
	}
	return nil
}

// tipo de cada campo
func (w *Writer) memberType(node model.Node, currentAssembly string) (byte, []byte, error) {
	switch v := node.(type) {
	case model.String:
		return binaryTypeString, nil, nil
	case model.Integer, model.Boolean:
		return binaryTypePrimitive, []byte{primitiveInt32}, nil
	case model.Null:
		return binaryTypeObject, nil, nil
	case *model.Object:
		assembly := v.Type.AssemblyFullName()
		if assembly == "mscorlib" && currentAssembly != "" && currentAssembly != "mscorlib" {
			assembly = currentAssembly
		}
		libID, ok := w.libIDs[assembly]
		if !ok {
			libID = w.library(assembly)
		}
		var info bytes.Buffer
		info.Write(encode7bit(len(v.Type.Name)))
		info.WriteString(v.Type.Name)
		var b [4]byte
		binary.LittleEndian.PutUint32(b[:], uint32(libID))
		info.Write(b[:])
		return binaryTypeClass, info.Bytes(), nil
	case *model.Array:
		if allStrings(v.Values) {
			return binaryTypeStringArray, nil, nil
		}
		return binaryTypeObjectArray, nil, nil
	default:
		return 0, nil, fmt.Errorf("nrbf: unsupported member value %T", node)
	}
}

func allStrings(nodes []model.Node) bool {
	if len(nodes) == 0 {
		return false
	}
	for _, n := range nodes {
		if _, ok := n.(model.String); !ok {
			return false
		}
	}
	return true
}

func isReferenceable(node model.Node) bool {
	switch node.(type) {
	case model.String, *model.Object, *model.Array:
		return true
	}
	return false
}

func (w *Writer) writeArray(arr *model.Array, id int32) error {
	stringArray := allStrings(arr.Values)
	if stringArray {
		w.buf.WriteByte(recordArraySingleString)
	} else {
		w.buf.WriteByte(recordArraySingleObject)
	}
	w.int32(id)
	w.int32(int32(len(arr.Values)))
	for _, val := range arr.Values {
		childID := w.nextID
		if isReferenceable(val) {
			w.nextID++
		}
		if err := w.writeValue(val, childID, true); err != nil {
			return err
		}
	}
	return nil
}

// atajo
func Encode(node model.Node) ([]byte, error) {
	if raw, ok := node.(model.Bytes); ok {
		return []byte(raw), nil
	}
	w := New()
	if err := w.Write(node); err != nil {
		return nil, err
	}
	return w.Bytes(), nil
}

// para losformatter
func Encode7bit(v int) []byte { return encode7bit(v) }
