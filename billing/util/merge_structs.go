package util

import (
	"reflect"
	"time"

	"dario.cat/mergo"
)

// timeTransformer is a custom transformer for mergo to handle time.Time zero values
type timeTransformer struct{}

func (t timeTransformer) Transformer(typ reflect.Type) func(dst, src reflect.Value) error {
	if typ == reflect.TypeOf(time.Time{}) {
		return func(dst, src reflect.Value) error {
			// If dst is zero time and src is not zero time, merge it
			if dst.Interface().(time.Time).IsZero() && !src.Interface().(time.Time).IsZero() {
				dst.Set(src)
			}
			return nil
		}
	}
	return nil
}

// MergeStructs merges fields from src into dst, but only for fields that are zero values in dst.
// This preserves any existing non-zero values in dst while filling in missing data from src.
// Uses the battle-tested mergo library to handle all edge cases including nested structs.
func MergeStructs(dst, src interface{}) error {
	// Use mergo.Merge with a custom transformer to handle time.Time properly
	return mergo.Merge(dst, src, mergo.WithTransformers(timeTransformer{}))
}
