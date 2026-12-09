package wire

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func readFixture(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "testdata", "fixtures", name))
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// decodeOrdered keeps object key order and the int/float split, which encoding/json drops.
func decodeOrdered(t *testing.T, data []byte) any {
	t.Helper()
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	v, err := decodeToken(dec)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func decodeToken(dec *json.Decoder) (any, error) {
	tok, err := dec.Token()
	if err != nil {
		return nil, err
	}
	switch tok := tok.(type) {
	case json.Delim:
		if tok == '[' {
			list := []any{}
			for dec.More() {
				v, err := decodeToken(dec)
				if err != nil {
					return nil, err
				}
				list = append(list, v)
			}
			_, err := dec.Token()
			return list, err
		}
		obj := &Array{}
		for dec.More() {
			key, err := dec.Token()
			if err != nil {
				return nil, err
			}
			v, err := decodeToken(dec)
			if err != nil {
				return nil, err
			}
			obj.Set(key.(string), v)
		}
		_, err := dec.Token()
		return obj, err
	case json.Number:
		if !strings.ContainsAny(tok.String(), ".eE") {
			if n, err := strconv.ParseInt(tok.String(), 10, 64); err == nil {
				return n, nil
			}
		}
		return tok.Float64()
	default:
		return tok, nil
	}
}
