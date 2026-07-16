package main

import (
	"encoding/hex"
	"fmt"
	"math/rand"
)

type Generator struct {
	rnd *rand.Rand
}

func NewGenerator(seed int64) *Generator {
	return &Generator{rnd: rand.New(rand.NewSource(seed))}
}

func (g *Generator) Records(s Schema, count int) ([]map[string]any, error) {
	if count < 0 {
		return nil, fmt.Errorf("count cannot be negative")
	}
	out := make([]map[string]any, count)
	for i := range out {
		record := make(map[string]any, len(s.Fields))
		for _, f := range s.Fields {
			v, err := g.value(f)
			if err != nil {
				return nil, err
			}
			record[f.Name] = v
		}
		out[i] = record
	}
	return out, nil
}

func (g *Generator) value(f Field) (any, error) {
	switch f.Type {
	case "string":
		return fmt.Sprintf("rpc-%04d", g.rnd.Intn(10000)), nil
	case "int":
		lo, hi := 0, 100
		if f.Min != nil {
			lo = *f.Min
		}
		if f.Max != nil {
			hi = *f.Max
		}
		if lo > hi {
			return nil, fmt.Errorf("field %q: invalid int range", f.Name)
		}
		return lo + g.rnd.Intn(hi-lo+1), nil
	case "bool":
		return g.rnd.Intn(2) == 0, nil
	case "choice":
		if len(f.Values) == 0 {
			return nil, fmt.Errorf("field %q: no choices", f.Name)
		}
		return f.Values[g.rnd.Intn(len(f.Values))], nil
	case "literal":
		return f.Value, nil
	case "hex":
		n := 8
		if f.Min != nil && *f.Min > 0 {
			n = *f.Min
		}
		if n > 64 {
			return nil, fmt.Errorf("field %q: hex length above 64", f.Name)
		}
		raw := make([]byte, (n+1)/2)
		g.rnd.Read(raw)
		text := hex.EncodeToString(raw)
		return "0x" + text[:n], nil
	case "uuid":
		b := make([]byte, 16)
		g.rnd.Read(b)
		b[6] = (b[6] & 0x0f) | 0x40
		b[8] = (b[8] & 0x3f) | 0x80
		return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16]), nil
	case "array":
		lo, hi := 1, 3
		if f.Min != nil {
			lo = *f.Min
		}
		if f.Max != nil {
			hi = *f.Max
		}
		if lo < 0 || hi < lo {
			return nil, fmt.Errorf("field %q: invalid array range", f.Name)
		}
		n := lo
		if hi > lo {
			n += g.rnd.Intn(hi - lo + 1)
		}
		items := make([]any, n)
		item := Field{Name: f.Name + "[]", Type: f.ItemType}
		for i := range items {
			v, err := g.value(item)
			if err != nil {
				return nil, err
			}
			items[i] = v
		}
		return items, nil
	default:
		return nil, fmt.Errorf("field %q: unsupported type %q", f.Name, f.Type)
	}
}
