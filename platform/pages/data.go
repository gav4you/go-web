package pages

import (
	"encoding"
	"encoding/json"
	"fmt"
	"reflect"
	"sync"
)

var (
	jsonMarshaler = reflect.TypeFor[json.Marshaler]()
	textMarshaler = reflect.TypeFor[encoding.TextMarshaler]()
)

// unseen returns an error if the JSON of v, which has been written by now, leaves
// out something that must have been meant for the page. JSON has no fields that
// begin with a small letter, and says nothing about them. Many structs have such
// fields on purpose. But a struct without any others is a mistake, and so is a name
// for JSON at a field that isn't there.
func unseen(v reflect.Value) error {
	if !v.IsValid() {
		return nil
	}
	open, err := look(v.Type())
	if err != nil || !open {
		return err
	}
	switch v.Kind() {
	case reflect.Interface, reflect.Pointer:
		return unseen(v.Elem())
	case reflect.Slice, reflect.Array:
		for i := range v.Len() {
			if err := unseen(v.Index(i)); err != nil {
				return err
			}
		}
	case reflect.Map:
		for all := v.MapRange(); all.Next(); {
			if err := unseen(all.Value()); err != nil {
				return err
			}
		}
	case reflect.Struct:
		for i := range v.NumField() {
			if written(v.Type().Field(i)) {
				if err := unseen(v.Field(i)); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

// written reports whether a field is in the JSON of its struct, or what it embeds.
func written(f reflect.StructField) bool {
	return (f.IsExported() || f.Anonymous) && f.Tag.Get("json") != "-"
}

// A view is what look has found out about a type.
type view struct {
	open bool
	err  error
}

var views sync.Map // from reflect.Type to view

// look does the work of unseen for all values of a type. open says that its values
// can have parts of other types, which only a look at the value shows.
func look(t reflect.Type) (open bool, err error) {
	if v, ok := views.Load(t); ok {
		return v.(view).open, v.(view).err
	}
	seen := map[reflect.Type]bool{}
	var visit func(t reflect.Type)
	visit = func(t reflect.Type) {
		if seen[t] || err != nil {
			return
		}
		seen[t] = true
		for _, m := range []reflect.Type{jsonMarshaler, textMarshaler} {
			if t.Implements(m) || reflect.PointerTo(t).Implements(m) {
				return
			}
		}
		switch t.Kind() {
		case reflect.Interface:
			open = true
		case reflect.Pointer, reflect.Slice, reflect.Array, reflect.Map:
			visit(t.Elem())
		case reflect.Struct:
			hidden, others := "", false
			for i := range t.NumField() {
				f := t.Field(i)
				tag := f.Tag.Get("json")
				if f.IsExported() || f.Anonymous || tag == "-" || f.Name == "_" {
					others = true
				} else if hidden = f.Name; tag != "" {
					err = fmt.Errorf("the data for the page: %s has a name for JSON, which leaves out fields that begin with a small letter, in %s", f.Name, t)
				}
				if written(f) {
					visit(f.Type)
				}
			}
			if hidden != "" && !others && err == nil {
				err = fmt.Errorf("the data for the page: JSON leaves out fields that begin with a small letter, such as %s in %s", hidden, t)
			}
		}
	}
	visit(t)
	views.Store(t, view{open, err})
	return open, err
}
