package sim

import (
	"reflect"
	"testing"
)

// fillCommand sets every field of v (a command's value) to something not
// zero, distinct per field, and fails on a field the wire can't carry (not
// exported: encoding/json drops it).
func fillCommand(t *testing.T, kind string, v reflect.Value, n *int) {
	t.Helper()
	switch v.Kind() {
	case reflect.Struct:
		for i := range v.NumField() {
			f := v.Type().Field(i)
			if !f.IsExported() {
				t.Errorf("%s: field %s.%s is not exported: it doesn't go over the wire", kind, v.Type().Name(), f.Name)
				continue
			}
			fillCommand(t, kind, v.Field(i), n)
		}
	case reflect.Bool:
		v.SetBool(true)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		*n++
		v.SetInt(int64(-*n))
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		*n++
		v.SetUint(uint64(*n))
	case reflect.String:
		*n++
		v.SetString("name " + string(rune('A'+*n%26)))
	case reflect.Slice:
		if v.Type().Elem().Kind() != reflect.Uint8 {
			t.Fatalf("%s: a slice of %s", kind, v.Type().Elem())
		}
		*n++
		v.SetBytes([]byte{byte(*n), 0, 0xFF})
	default:
		t.Fatalf("%s: a field of kind %s", kind, v.Kind())
	}
}

// Every command kind goes over the wire and comes back equal, every field
// set; its wire name is its kind.
func TestCommandKindsRoundTrip(t *testing.T) {
	kinds := CommandKinds()
	if len(kinds) < 50 {
		t.Fatalf("%d kinds", len(kinds))
	}
	for _, kind := range kinds {
		zero := NewCommand(kind)
		p := reflect.New(reflect.TypeOf(zero))
		n := 0
		fillCommand(t, kind, p.Elem(), &n)
		cmd := p.Elem().Interface().(Command)
		if CommandKind(cmd) != kind {
			t.Errorf("%s: wire name %s", kind, CommandKind(cmd))
		}
		args, err := EncodeCommand(cmd)
		if err != nil {
			t.Fatalf("%s: %v", kind, err)
		}
		back, err := DecodeCommand(kind, args)
		if err != nil {
			t.Fatalf("%s: %v", kind, err)
		}
		if !reflect.DeepEqual(back, cmd) {
			t.Errorf("%s: %+v came back as %+v", kind, cmd, back)
		}
	}
	if NewCommand("NoSuchCommand") != nil {
		t.Error("an unknown kind made")
	}
}
