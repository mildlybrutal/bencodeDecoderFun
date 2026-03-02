package bencode

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
)

// Bencoding specification
// String: <length>:<string>
// Integers: i <int> e
// List: l <bencoded values> e
// Dictionary : d <bencoded string> <bencoded values> e

type Decoder struct {
	reader *bufio.Reader
}

func NewDecoder(r io.Reader) *Decoder {
	return &Decoder{
		reader: bufio.NewReader(r),
	}
}

func (d *Decoder) Decode() (any, error) {
	ch, err := d.reader.Peek(1)
	if err != nil {
		return nil, err
	}

	switch ch[0] {
	case 'i':
		return d.decodeInt()
	case 'l':
		return d.decodeList()
	case 'd':
		return d.decodeDict()
	default:
		if ch[0] >= '0' && ch[0] <= '9' {
			return d.decodeString()
		}
		return nil, fmt.Errorf("invalid bencode type: %q", ch[0])
	}
}

func (d *Decoder) decodeString() (string, error) {
	lenBuf, err := d.reader.ReadString(':')
	if err != nil {
		return "", err
	}

	length, _ := strconv.Atoi(lenBuf[:len(lenBuf)-1])

	data := make([]byte, length)

	_, err = io.ReadFull(d.reader, data)

	return string(data), err
}

func (d *Decoder) decodeInt() (int64, error) {
	d.reader.ReadByte()
	data, err := d.reader.ReadString('e')
	if err != nil {
		return 0, err
	}
	return strconv.ParseInt(data[:len(data)-1], 10, 64)
}

func (d *Decoder) decodeList() ([]any, error) {
	d.reader.ReadByte()
	var list []any
	for {
		ch, _ := d.reader.Peek(1)
		if ch[0] == 'e' {
			d.reader.ReadByte()
			break
		}
		val, err := d.Decode()
		if err != nil {
			return nil, err
		}
		list = append(list, val)
	}

	return list, nil
}

func (d *Decoder) decodeDict() (map[string]any, error) {
	d.reader.ReadByte() // Consumes 'd'
	dict := make(map[string]any)

	for {
		ch, _ := d.reader.Peek(1)
		if ch[0] == 'e' {
			d.reader.ReadByte() // Consumes 'e'
			break
		}

		key, err := d.decodeString()
		if err != nil {
			return nil, err
		}
		val, err := d.Decode()
		if err != nil {
			return nil, err
		}
		dict[key] = val
	}
	return dict, nil
}
