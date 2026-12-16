package httpadapter

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"net/http"
	"slices"

	"github.com/getkin/kin-openapi/openapi3"

	"github.com/jmmorell/mealmanager/internal/adapters/http/api"
	"github.com/jmmorell/mealmanager/internal/domain"
)

// operationInputs is what the spec lets a client send to one operation.
type operationInputs struct {
	query map[string]bool
	// body is nil when the operation takes none.
	body *openapi3.SchemaRef
}

// newUnknownInputRejecter returns middleware that refuses the query parameters
// and body fields the spec doesn't declare, which the generated code ignores,
// so that a client learns of a misspelt one. Operations without inputs, which
// don't document an invalid request, accept anything.
func newUnknownInputRejecter() (api.MiddlewareFunc, error) {
	inputs, err := inputsByRoute()
	if err != nil {
		return nil, err
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			known, ok := inputs[r.Pattern]
			if !ok {
				next.ServeHTTP(w, r)
				return
			}

			var unknown []domain.FieldError
			for _, name := range slices.Sorted(maps.Keys(r.URL.Query())) {
				if !known.query[name] {
					unknown = append(unknown, domain.FieldError{Field: name, Message: "is not a parameter of this operation"})
				}
			}
			if known.body != nil {
				body, err := io.ReadAll(r.Body)
				if err != nil {
					writeInvalidRequest(w, r, fmt.Errorf("read body: %w", err))
					return
				}
				r.Body = io.NopCloser(bytes.NewReader(body))
				var document any
				// The generated code reports a body that doesn't decode.
				if json.NewDecoder(bytes.NewReader(body)).Decode(&document) == nil {
					unknown = append(unknown, unknownFields(document, known.body, "")...)
				}
			}
			if len(unknown) > 0 {
				writeError(w, r, &domain.ValidationError{Fields: unknown})
				return
			}
			next.ServeHTTP(w, r)
		})
	}, nil
}

// inputsByRoute returns the inputs of the operations that document an invalid
// request, by their ServeMux pattern.
func inputsByRoute() (map[string]operationInputs, error) {
	spec, err := api.GetSpec()
	if err != nil {
		return nil, fmt.Errorf("load OpenAPI spec: %w", err)
	}
	routes := map[string]operationInputs{}
	for path, item := range spec.Paths.Map() {
		for method, operation := range item.Operations() {
			if operation.Responses.Status(http.StatusBadRequest) == nil {
				continue
			}
			inputs := operationInputs{query: map[string]bool{}}
			for _, parameter := range slices.Concat(item.Parameters, operation.Parameters) {
				if parameter.Value.In == openapi3.ParameterInQuery {
					inputs.query[parameter.Value.Name] = true
				}
			}
			if operation.RequestBody != nil {
				inputs.body = operation.RequestBody.Value.Content["application/json"].Schema
			}
			routes[method+" "+path] = inputs
		}
	}
	return routes, nil
}

// unknownFields returns the fields of value, at any depth, that schema closes
// the door to with `additionalProperties: false`. path is where value is in
// the document, or empty for the whole of it. Values of the wrong type are
// left for the generated code to report.
func unknownFields(value any, schema *openapi3.SchemaRef, path string) []domain.FieldError {
	if schema == nil {
		return nil
	}
	var unknown []domain.FieldError
	switch value := value.(type) {
	case map[string]any:
		open := schema.Value.AdditionalProperties.Has
		closed := open != nil && !*open
		for _, name := range slices.Sorted(maps.Keys(value)) {
			field := name
			if path != "" {
				field = path + "." + name
			}
			property, known := schema.Value.Properties[name]
			switch {
			case known:
				unknown = append(unknown, unknownFields(value[name], property, field)...)
			case closed:
				unknown = append(unknown, domain.FieldError{Field: field, Message: "is not a known field"})
			}
		}
	case []any:
		for i, item := range value {
			unknown = append(unknown, unknownFields(item, schema.Value.Items, fmt.Sprintf("%s[%d]", path, i))...)
		}
	}
	return unknown
}
