// Package sign provides deterministic canonicalization of IR documents for
// signing. The canonical form excludes the "signature" field at any depth and
// omits "boundDPU" when it is the empty string, then emits JSON with sorted
// map keys and no extraneous whitespace.
package sign

import (
	"bytes"
	"encoding/json"
	"fmt"
	"sort"
)

// Canonical returns a deterministic, compact JSON encoding of v suitable for
// signing. Maps have their keys sorted; any key literally named "signature" is
// dropped at every depth; a key named "boundDPU" whose value is the empty
// string is also dropped. Arrays are walked element-by-element so that maps
// nested inside arrays receive the same treatment. Unknown types fall back to
// json.Marshal.
func Canonical(v interface{}) ([]byte, error) {
	var buf bytes.Buffer
	if err := writeCanonical(&buf, v); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func writeCanonical(buf *bytes.Buffer, v interface{}) error {
	switch t := v.(type) {
	case map[string]interface{}:
		return writeMap(buf, t)
	case []interface{}:
		return writeSlice(buf, t)
	default:
		// Fallback to json.Marshal for scalars and any unrecognized type.
		b, err := json.Marshal(v)
		if err != nil {
			return fmt.Errorf("sign: marshal scalar: %w", err)
		}
		// Compact to strip any incidental whitespace.
		var compact bytes.Buffer
		if err := json.Compact(&compact, b); err != nil {
			return fmt.Errorf("sign: compact scalar: %w", err)
		}
		buf.Write(compact.Bytes())
		return nil
	}
}

func writeMap(buf *bytes.Buffer, m map[string]interface{}) error {
	keys := make([]string, 0, len(m))
	for k := range m {
		if k == "signature" {
			continue
		}
		if k == "boundDPU" {
			if s, ok := m[k].(string); ok && s == "" {
				continue
			}
		}
		keys = append(keys, k)
	}
	sort.Strings(keys)

	buf.WriteByte('{')
	for i, k := range keys {
		if i > 0 {
			buf.WriteByte(',')
		}
		kb, err := json.Marshal(k)
		if err != nil {
			return fmt.Errorf("sign: marshal key %q: %w", k, err)
		}
		buf.Write(kb)
		buf.WriteByte(':')
		if err := writeCanonical(buf, m[k]); err != nil {
			return err
		}
	}
	buf.WriteByte('}')
	return nil
}

func writeSlice(buf *bytes.Buffer, s []interface{}) error {
	buf.WriteByte('[')
	for i, el := range s {
		if i > 0 {
			buf.WriteByte(',')
		}
		if err := writeCanonical(buf, el); err != nil {
			return err
		}
	}
	buf.WriteByte(']')
	return nil
}
