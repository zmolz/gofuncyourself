package sliceutil

import (
	"fmt"
	"reflect"
)

// Flatten takes a slice of dimension >= 2, and flattens it by 1 dimension
func Flatten[T any](xss [][]T) []T {
	var xs []T

	for _, inner := range xss {
		xs = append(xs, inner...)
	}

	return xs
}

// ArbitraryFlatten takes a slice of dimension >= 2, and flattens it until the result is of a level of nested.
func ArbitraryFlatten[Out any](list any) (Out, error) {
	var zero Out

	// get reflect type for Out type parameter
	targetType := reflect.TypeFor[Out]()

	// convert go value to reflect value
	current := reflect.ValueOf(list)
	if !current.IsValid() {
		return zero, fmt.Errorf("input is nil")
	}

	// until current type == target type, flatten slice
	for current.Type() != targetType {
		flattened, err := flattenOnce(current)
		if err != nil {
			return zero, err
		}

		current = flattened
	}

	// convert reflect value to go type "any"
	out := current.Interface()

	// then cast into "Out" type
	return out.(Out), nil
}

func flattenOnce(v reflect.Value) (reflect.Value, error) {
	if v.Kind() != reflect.Slice {
		return reflect.Value{}, fmt.Errorf("cannot flatten non-slice type %v", v.Type())
	}

	if v.Len() == 0 {
		return reflect.Value{}, fmt.Errorf("cannot infer flattened type from empty slice %v", v.Type())
	}

	elemType := v.Elem().Type()

	if elemType.Kind() != reflect.Slice {
		return reflect.Value{}, fmt.Errorf("cannot flatten %v by one dimension", v.Type())
	}

	newElemType := elemType.Elem()
	outType := reflect.SliceOf(newElemType)

	totalLen := 0
	for i := range v.Len() {
		inner := v.Index(i)
		if inner.Kind() != reflect.Slice {
			return reflect.Value{}, fmt.Errorf("element %d is not a slice", i)
		}
		totalLen += inner.Len()
	}

	out := reflect.MakeSlice(outType, 0, totalLen)

	for i := range v.Len() {
		out = reflect.AppendSlice(out, v.Index(i))
	}

	return out, nil
}
