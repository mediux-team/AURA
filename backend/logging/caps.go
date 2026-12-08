package logging

import (
	"fmt"
	"reflect"
	"slices"
)

// How much of a step's result and warnings is written, so one step can't make a run's line huge
const (
	maxResultItems   = 50
	maxResultTextLen = 2000
)

// capResults cuts long lists, maps and text in the steps' results and warnings
func capResults(actions []*LogAction) {
	for _, action := range actions {
		action.mu.Lock()
		capFields(action.Result)
		capFields(action.Warnings)
		action.mu.Unlock()
		capResults(action.SubActions)
	}
}

func capFields(fields map[string]any) {
	for key, value := range fields {
		if capped, cut := capValue(value); cut {
			fields[key] = capped
		}
	}
}

// capValue is the value cut to its first items or characters, with how much was left out
func capValue(value any) (any, bool) {
	if text, ok := value.(string); ok {
		runes := []rune(text)
		if len(runes) <= maxResultTextLen {
			return value, false
		}
		return fmt.Sprintf("%s… (%d more characters)", string(runes[:maxResultTextLen]), len(runes)-maxResultTextLen), true
	}
	v := reflect.ValueOf(value)
	switch v.Kind() {
	case reflect.Slice, reflect.Array:
		if v.Len() <= maxResultItems {
			return value, false
		}
		capped := make([]any, 0, maxResultItems+1)
		for i := range maxResultItems {
			capped = append(capped, v.Index(i).Interface())
		}
		return append(capped, fmt.Sprintf("… and %d more", v.Len()-maxResultItems)), true
	case reflect.Map:
		if v.Len() <= maxResultItems || v.Type().Key().Kind() != reflect.String {
			return value, false
		}
		keys := make([]string, 0, v.Len())
		for _, key := range v.MapKeys() {
			keys = append(keys, key.String())
		}
		slices.Sort(keys)
		capped := make(map[string]any, maxResultItems+1)
		for _, key := range keys[:maxResultItems] {
			capped[key] = v.MapIndex(reflect.ValueOf(key).Convert(v.Type().Key())).Interface()
		}
		capped["…"] = fmt.Sprintf("and %d more", v.Len()-maxResultItems)
		return capped, true
	}
	return value, false
}
