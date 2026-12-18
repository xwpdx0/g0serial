package nrbf

import (
	"bytes"
	"encoding/binary"

	"g0serial/internal/model"
)

// registros a mano
type RawWriter struct {
	buf bytes.Buffer
}

// vacio
func NewRaw() *RawWriter { return &RawWriter{} }

func (w *RawWriter) byte(v byte) { w.buf.WriteByte(v) }

func (w *RawWriter) int32(v int32) {
	var b [4]byte
	binary.LittleEndian.PutUint32(b[:], uint32(v))
	w.buf.Write(b[:])
}

func (w *RawWriter) str(s string) {
	w.buf.Write(encode7bit(len(s)))
	w.buf.WriteString(s)
}

// cabecera
func (w *RawWriter) Header() {
	w.byte(recordSerializedStreamHeader)
	w.int32(1)
	w.int32(-1)
	w.int32(1)
	w.int32(0)
}

// libreria
func (w *RawWriter) Library(id int32, name string) {
	w.byte(recordBinaryLibrary)
	w.int32(id)
	w.str(name)
}

// lo comun
func (w *RawWriter) classInfo(id int32, name string, members []string, types []byte, extras [][]byte) {
	w.int32(id)
	w.str(name)
	w.int32(int32(len(members)))
	for _, m := range members {
		w.str(m)
	}
	for i, t := range types {
		w.byte(t)
		if i < len(extras) && extras[i] != nil {
			w.buf.Write(extras[i])
		}
	}
}

// clase con libreria
func (w *RawWriter) ClassWithMembersAndTypes(id int32, name string, members []string, types []byte, extras [][]byte, libID int32) {
	w.byte(recordClassWithMembersAndTypes)
	w.classInfo(id, name, members, types, extras)
	w.int32(libID)
}

// clase del sistema
func (w *RawWriter) SystemClassWithMembersAndTypes(id int32, name string, members []string, types []byte, extras [][]byte) {
	w.byte(4)
	w.classInfo(id, name, members, types, extras)
}

// cls reutilizada
func (w *RawWriter) ClassWithID(id int32, metadataID int32) {
	w.byte(recordClassWithID)
	w.int32(id)
	w.int32(metadataID)
}

// string
func (w *RawWriter) String(id int32, value string) {
	w.byte(recordBinaryObjectString)
	w.int32(id)
	w.str(value)
}

// referencia
func (w *RawWriter) Ref(id int32) {
	w.byte(recordMemberReference)
	w.int32(id)
}

// int
func (w *RawWriter) Int32(v int32) { w.int32(v) }

// registro 13
func (w *RawWriter) NullMultiple256(count byte) {
	w.byte(13)
	w.byte(count)
}

// array de strings
func (w *RawWriter) ArrayString(id int32, length int32) {
	w.byte(recordArraySingleString)
	w.int32(id)
	w.int32(length)
}

// array de bytes
func (w *RawWriter) ArrayByte(id int32, data []byte) {
	w.byte(15)
	w.int32(id)
	w.int32(int32(len(data)))
	w.buf.Write(data)
}

// fin
func (w *RawWriter) Bytes() model.Bytes {
	out := append([]byte(nil), w.buf.Bytes()...)
	out = append(out, recordMessageEnd)
	return model.Bytes(out)
}
