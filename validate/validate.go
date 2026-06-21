package validate

import (
	"errors"
	"fmt"
	"reflect"
)

var ErrRequired error = errors.New("cannot be empty or zero value for its type")

// HasValue checks a struct for fields with the `validate:"hasvalue"` tag
// and returns an error if any of those fields have a zero value.
//
// The function accepts any struct or a pointer to a struct. It returns a single
// error that joins all individual validation errors.
//
// The error message for a field can be customized by adding a `label` tag.
// For example:
//
//	Name string `validate:"hasvalue" label:"Full Name"`
func HasValue(s any) error {
	var errs []error

	v := reflect.ValueOf(s)
	if v.Kind() == reflect.Pointer {
		v = v.Elem()
	}

	if v.Kind() != reflect.Struct {
		return fmt.Errorf("expected a struct, but got %s", v.Kind())
	}

	t := v.Type()

	// Iterate through all fields of the struct
	for i := 0; i < v.NumField(); i++ {
		field := v.Field(i)
		fieldType := t.Field(i)

		// Check if the field has the "validate:required" tag
		if fieldType.Tag.Get("validate") == "hasvalue" {
			// Check if the field has a zero value for its type
			if field.IsZero() {
				// Use the custom label tag, or fall back to the actual field name
				fieldName := fieldType.Tag.Get("label")
				if fieldName == "" {
					fieldName = fieldType.Name
				}
				errs = append(errs, fmt.Errorf("%s: %w (%s)", fieldName, ErrRequired, fieldType.Type.String()))
			}
		}
	}
	return errors.Join(errs...)
}
