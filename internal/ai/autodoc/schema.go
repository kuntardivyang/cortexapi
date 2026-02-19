package autodoc

import (
	"encoding/json"
	"fmt"
	"net"
	"regexp"
	"strings"
)

// InferredSchema represents a JSON schema inferred from traffic samples.
type InferredSchema struct {
	Type       string                    `json:"type"`
	Properties map[string]*FieldSchema   `json:"properties,omitempty"`
	Items      *InferredSchema           `json:"items,omitempty"`
	Required   []string                  `json:"required,omitempty"`
}

type FieldSchema struct {
	Type       string                  `json:"type"`
	Format     string                  `json:"format,omitempty"`
	Enum       []interface{}           `json:"enum,omitempty"`
	Properties map[string]*FieldSchema `json:"properties,omitempty"`
	Items      *InferredSchema         `json:"items,omitempty"`
	Required   []string                `json:"required,omitempty"`
	SeenCount  int                     `json:"-"`
}

// InferSchema analyzes multiple JSON body samples and infers a schema.
func InferSchema(bodySamples []string) *InferredSchema {
	if len(bodySamples) == 0 {
		return nil
	}

	var parsed []map[string]interface{}
	for _, s := range bodySamples {
		if s == "" {
			continue
		}
		var obj map[string]interface{}
		if err := json.Unmarshal([]byte(s), &obj); err != nil {
			continue
		}
		parsed = append(parsed, obj)
	}

	if len(parsed) == 0 {
		return nil
	}

	fields := inferFields(parsed)

	// Determine required fields (present in >90% of samples)
	threshold := int(float64(len(parsed)) * 0.9)
	var required []string
	for name, f := range fields {
		if f.SeenCount >= threshold {
			required = append(required, name)
		}
	}

	return &InferredSchema{
		Type:       "object",
		Properties: fields,
		Required:   required,
	}
}

func inferFields(samples []map[string]interface{}) map[string]*FieldSchema {
	fields := make(map[string]*FieldSchema)
	valueTracker := make(map[string]map[string]bool) // field -> distinct values

	for _, obj := range samples {
		for key, val := range obj {
			if _, ok := fields[key]; !ok {
				fields[key] = &FieldSchema{}
				valueTracker[key] = make(map[string]bool)
			}
			fields[key].SeenCount++

			t, format := inferType(val)
			fields[key].Type = t
			if format != "" {
				fields[key].Format = format
			}

			// Track distinct values for enum detection
			if t == "string" {
				if str, ok := val.(string); ok && len(str) < 100 {
					valueTracker[key][str] = true
				}
			}

			// Recurse into nested objects
			if nested, ok := val.(map[string]interface{}); ok {
				nestedSamples := []map[string]interface{}{nested}
				fields[key].Properties = inferFields(nestedSamples)
			}
		}
	}

	// Detect enums (< 10 distinct string values)
	for key, distinct := range valueTracker {
		if len(distinct) > 1 && len(distinct) <= 10 && fields[key].Type == "string" {
			var enums []interface{}
			for v := range distinct {
				enums = append(enums, v)
			}
			fields[key].Enum = enums
		}
	}

	return fields
}

func inferType(val interface{}) (string, string) {
	switch v := val.(type) {
	case string:
		return "string", detectFormat(v)
	case float64:
		if v == float64(int64(v)) {
			return "integer", ""
		}
		return "number", ""
	case bool:
		return "boolean", ""
	case []interface{}:
		return "array", ""
	case map[string]interface{}:
		return "object", ""
	case nil:
		return "string", "" // nullable, default to string
	default:
		return "string", ""
	}
}

var (
	emailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
	uuidRegex  = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)
	urlRegex   = regexp.MustCompile(`^https?://`)
)

func detectFormat(s string) string {
	if emailRegex.MatchString(s) {
		return "email"
	}
	if uuidRegex.MatchString(strings.ToLower(s)) {
		return "uuid"
	}
	if urlRegex.MatchString(s) {
		return "uri"
	}
	if net.ParseIP(s) != nil {
		return "ipv4"
	}
	if _, err := fmt.Sscanf(s, "%d-%d-%dT%d:%d:%d", new(int), new(int), new(int), new(int), new(int), new(int)); err == nil {
		return "date-time"
	}
	if _, err := fmt.Sscanf(s, "%d-%d-%d", new(int), new(int), new(int)); err == nil {
		return "date"
	}
	return ""
}
