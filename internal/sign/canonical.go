// Package sign provides deterministic canonicalization of IR documents for
// signing. The canonical form drops the envelope-level "signature" field and
// the envelope-level empty "boundDPU" field, then emits JSON with sorted map
// keys and no extraneous whitespace.
//
// Envelope-level means depth 0 — the top of the spec map the webhook signs.
// Nested occurrences of "signature" or "boundDPU" at any other depth are part
// of the domain data and must participate in signing. Dropping them
// recursively would create a signature forgery hole: an attacker could
// mutate a nested signature value without invalidating the top-level
// signature, because the canonical bytes never included it.
//
// See /cso Finding #1 (2026-04-15) for the forgery scenario.
package sign

import (
	"bytes"
	"encoding/json"
	"fmt"
	"sort"
)

// Canonical returns a deterministic, compact JSON encoding of v suitable for
// signing. Map keys are sorted; at depth 0 the keys "signature" and
// "boundDPU" (when empty-string) are dropped. At every other depth, all
// keys are preserved. Arrays are walked element-by-element; the depth
// counter increments each time we descend into a map or array so that maps
// inside arrays are also treated as "not depth 0." Unknown types fall
// through to json.Marshal.
func Canonical(v interface{}) ([]byte, error) {
	var buf bytes.Buffer
	if err := writeCanonical(&buf, v, 0); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func writeCanonical(buf *bytes.Buffer, v interface{}, depth int) error {
	switch t := v.(type) {
	case map[string]interface{}:
		return writeMap(buf, t, depth)
	case []interface{}:
		return writeSlice(buf, t, depth)
	default:
		// Fallback to json.Marshal for scalars and any unrecognized type.
		b, err := json.Marshal(v)
		if err != nil {
			return fmt.Errorf("sign: marshal scalar: %w", err)
		}
		var compact bytes.Buffer
		if err := json.Compact(&compact, b); err != nil {
			return fmt.Errorf("sign: compact scalar: %w", err)
		}
		buf.Write(compact.Bytes())
		return nil
	}
}

func writeMap(buf *bytes.Buffer, m map[string]interface{}, depth int) error {
	keys := make([]string, 0, len(m))
	for k := range m {
		// Envelope-level drops only apply at depth 0 (the top of the spec).
		// Any deeper occurrence of these keys is domain data and MUST be
		// signed, or an attacker can tamper with it undetected.
		if depth == 0 && k == "signature" {
			continue
		}
		if depth == 0 && k == "boundDPU" {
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
		// Descending into a value: depth+1. Once depth>0, envelope-level
		// filtering does not apply to anything inside.
		if err := writeCanonical(buf, m[k], depth+1); err != nil {
			return err
		}
	}
	buf.WriteByte('}')
	return nil
}

func writeSlice(buf *bytes.Buffer, s []interface{}, depth int) error {
	buf.WriteByte('[')
	for i, el := range s {
		if i > 0 {
			buf.WriteByte(',')
		}
		// Array items are past the envelope; depth+1.
		if err := writeCanonical(buf, el, depth+1); err != nil {
			return err
		}
	}
	buf.WriteByte(']')
	return nil
}
