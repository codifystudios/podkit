package compose_test

import (
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/codifystudios/podkit/compose/types"
)

// Every key of the model has to be named in the support document.
func TestSupportDocument(t *testing.T) {
	data, err := os.ReadFile("../../docs/COMPOSE.md")
	if err != nil {
		t.Fatal(err)
	}
	document := string(data)

	seen := map[reflect.Type]bool{}
	var walk func(reflect.Type)
	walk = func(kind reflect.Type) {
		switch kind.Kind() {
		case reflect.Pointer, reflect.Slice, reflect.Map:
			walk(kind.Elem())
		case reflect.Struct:
			if seen[kind] {
				return
			}
			seen[kind] = true
			for field := range kind.Fields() {
				key, _, _ := strings.Cut(field.Tag.Get("yaml"), ",")
				if key == "" || key == "-" {
					continue
				}
				if !strings.Contains(document, "`"+key+"`") {
					t.Errorf("%s: `%s` is not documented", kind.Name(), key)
				}
				walk(field.Type)
			}
		}
	}
	walk(reflect.TypeFor[types.Project]())
}
