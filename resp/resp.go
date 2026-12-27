package main

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
)

const (
	STRING  = '+'
	ERROR   = '-'
	INTEGER = ':'
	BULK    = '$'
	ARRAY   = '*'
)

type Resp struct {
	reader *bufio.Reader
}

func NewResp(reader io.Reader) *Resp {
	return &Resp{reader: bufio.NewReader(reader)}
}

type Value struct {
	typ   string
	str   string
	num   int
	bulk  string
	array []Value
}

func (r *Resp) readline() (line []byte, n int, err error) {
	for {
		b, err := r.reader.ReadByte()
		if err != nil {
			return nil, 0, err
		}
		n += 1
		line = append(line, b)
		if len(line) >= 2 && line[len(line)-2] == '\r' {
			break
		}
	}
	return line[:len(line)-2], n, nil
}
func (r *Resp) readInteger() (x, n int, err error) {
	line, n, err := r.readline()
	if err != nil {
		return 0, 0, err
	}
	i64, err := strconv.ParseInt(string(line), 10, 64)
	if err != nil {
		return 0, n, err
	}

	return int(i64), n, nil
}

func (r *Resp) readBulk() (Value, error) {

	v := Value{}
	v.typ = "bulk"
	l, _, err := r.readInteger()
	if err != nil {
		return v, err
	}
	bulk := make([]byte, l)
	r.reader.Read(bulk)
	v.bulk = string(bulk)
	r.readline()
	return v, nil
}

func (r *Resp) readArray() (Value, error) {
	v := Value{}
	v.typ = "array"
	l, _, err := r.readInteger()
	if err != nil {
		return v, err
	}
	v.array = make([]Value, l)
	for i := 0; i < l; i++ {
		val, err := r.Read()
		if err != nil {
			return v, err
		}
		v.array[i] = val
	}

	return v, nil
}

func (r *Resp) Read() (Value, error) {
	_type, err := r.reader.ReadByte()
	if err != nil {
		return Value{}, err
	}

	switch _type {
	case ARRAY:
		return r.readArray()
	case BULK:
		return r.readBulk()
	default:
		fmt.Printf("Unknown type: %v", string(_type))
		return Value{}, nil
	}
}

type Writer struct {
	writer io.Writer
}

func NewWriter(w io.Writer) *Writer {
	return &Writer{writer: w}
}

func (w *Writer) Write(v Value) error {
	var bytes = v.Marshal()
	_, err := w.writer.Write(bytes)
	if err != nil {
		return err
	}
	return nil
}

func (v Value) Marshal() []byte {
	switch v.typ {
	case "string":
		return v.marshalString()
	case "array":
		return v.marshalArray()
	case "bulk":
		return v.marshalBulk()
	case "error":
		return v.marshalError()
	case "null":
		return v.marshalNull()
	default:
		return []byte{}
	}

}
func (v Value) marshalString() []byte {
	var buf []byte
	buf = append(buf, STRING)
	buf = append(buf, v.str...)
	buf = append(buf, '\r', '\n')
	return buf
}
func (v Value) marshalArray() []byte {
	l := len(v.array)
	var buf []byte
	buf = append(buf, ARRAY)
	buf = append(buf, strconv.Itoa(l)...)
	buf = append(buf, '\r', '\n')
	for i := 0; i < l; i++ {
		buf = append(buf, v.array[i].Marshal()...)
	}
	return buf
}
func (v Value) marshalBulk() []byte {
	var buf []byte
	buf = append(buf, BULK)
	buf = append(buf, strconv.Itoa(len(v.bulk))...)
	buf = append(buf, '\r', '\n')
	buf = append(buf, v.bulk...)
	buf = append(buf, '\r', '\n')
	return buf
}
func (v Value) marshalError() []byte {
	var buf []byte

	buf = append(buf, ERROR)
	buf = append(buf, v.str...)
	buf = append(buf, '\r', '\n')

	return buf
}
func (v Value) marshalNull() []byte {
	return []byte("$-1\r\n")
}
