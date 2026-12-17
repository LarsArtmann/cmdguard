package core

import (
	"fmt"
	"reflect"
	"slices"
)

// A `values` tag on a slice or array field constrains each element, never the
// flag's rendered form: `--items a` is the element "a" and must not be
// checked as "[a]" (which rejected every value before). The three places that
// check values — flag validation, the construction-time default check, and
// ValidateConfig — share the helpers below, so they agree on what an element
// is and on the error that names one.

// isListKind reports whether t is a slice or an array, directly or behind a
// pointer, so a `values` tag applies to each of its elements.
func isListKind(t reflect.Type) bool {
	for t != nil && t.Kind() == reflect.Pointer {
		t = t.Elem()
	}

	if t == nil {
		return false
	}

	return t.Kind() == reflect.Slice || t.Kind() == reflect.Array
}

// newEnumElementError reports element, one value of a list flag, as outside
// the allowed values. It wraps ErrInvalidEnum like the single-value error.
func newEnumElementError(flag, element string, allowed []string) error {
	return fmt.Errorf("%w: %q element %q, allowed: %v", ErrInvalidEnum, flag, element, allowed)
}

// listFieldElements returns the string form of every element of a slice or
// array field. A nil list, or a field that holds no list, has no elements.
func listFieldElements(field reflect.Value) []string {
	for field.IsValid() && (field.Kind() == reflect.Pointer || field.Kind() == reflect.Interface) {
		if field.IsNil() {
			return nil
		}

		field = field.Elem()
	}

	if !field.IsValid() || (field.Kind() != reflect.Slice && field.Kind() != reflect.Array) {
		return nil
	}

	elements := make([]string, 0, field.Len())
	for i := range field.Len() {
		elements = append(elements, formatFieldValue(field.Index(i)))
	}

	return elements
}

// firstDisallowed returns the first element that allowed does not list, and
// whether there is one. An empty element list has none.
func firstDisallowed(elements, allowed []string) (string, bool) {
	for _, element := range elements {
		if !slices.Contains(allowed, element) {
			return element, true
		}
	}

	return "", false
}
