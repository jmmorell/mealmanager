package domain

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// FieldError says why one field of an input is invalid. Field is the path of
// the field in the documents clients send, such as lines[0].quantity, so that
// a client can find it without knowing the domain's names.
type FieldError struct {
	Field   string
	Message string
}

// ValidationError lists every invalid field of an input.
type ValidationError struct {
	Fields []FieldError
}

func (e *ValidationError) Error() string {
	parts := make([]string, len(e.Fields))
	for i, f := range e.Fields {
		parts[i] = f.Field + " " + f.Message
	}
	return "invalid input: " + strings.Join(parts, "; ")
}

// validator collects field errors so that an input reports all of them at once.
type validator struct {
	fields []FieldError
}

func (v *validator) add(field, message string) {
	v.fields = append(v.fields, FieldError{Field: field, Message: message})
}

func (v *validator) err() error {
	if len(v.fields) == 0 {
		return nil
	}
	return &ValidationError{Fields: v.fields}
}

const maxNameLength = 200

// name returns value trimmed, checking it is a name of 1 to 200 characters.
func (v *validator) name(field, value string) string {
	value = strings.TrimSpace(value)
	switch n := utf8.RuneCountInString(value); {
	case n == 0:
		v.add(field, "must not be empty")
	case n > maxNameLength:
		v.add(field, fmt.Sprintf("must be at most %d characters", maxNameLength))
	}
	return value
}

func (v *validator) notNegative(field string, value float64) {
	if value < 0 {
		v.add(field, "must not be negative")
	}
}

func (v *validator) between(field string, value, minimum, maximum float64) {
	if value < minimum || value > maximum {
		v.add(field, fmt.Sprintf("must be between %v and %v", minimum, maximum))
	}
}

// positive checks an optional value that must be above 0 and at most maximum.
func (v *validator) positive(field string, value *float64, maximum int) {
	if value != nil && (*value <= 0 || *value > float64(maximum)) {
		v.add(field, fmt.Sprintf("must be greater than 0 and at most %d", maximum))
	}
}

// set checks that every value is one of known, and returns them without
// repeats in the order of known. A nil slice means the field is missing.
func set[T comparable](v *validator, field string, values, known []T) []T {
	if values == nil {
		v.add(field, "is required")
		return nil
	}
	present := map[T]bool{}
	for i, value := range values {
		if !contains(known, value) {
			v.add(fmt.Sprintf("%s[%d]", field, i), fmt.Sprintf("%v is not a known value", value))
			continue
		}
		present[value] = true
	}
	return inOrder(known, present)
}

func contains[T comparable](values []T, value T) bool {
	for _, v := range values {
		if v == value {
			return true
		}
	}
	return false
}
