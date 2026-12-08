package ds

import (
	"fmt"
	"math"
	"reflect"
	"strconv"
)

type Dump struct {
	client *Client
	ids    []string
}

func (d *Dump) Label(label string) *Dump {
	if d == nil || d.client == nil {
		return d
	}
	d.client.sendPatch(d.ids, "label", UiV5{Label: label})
	return d
}

func (d *Dump) Screen(name string) *Dump {
	if d == nil || d.client == nil {
		return d
	}
	d.client.sendPatch(d.ids, "screen", UiV5{Screen: name})
	return d
}

func (d *Dump) Color(color string) *Dump {
	if d == nil || d.client == nil {
		return d
	}
	d.client.sendPatch(d.ids, "color", UiV5{Color: color})
	return d
}

func (d *Dump) Info() *Dump    { return d.Blue() }
func (d *Dump) Success() *Dump { return d.Green() }
func (d *Dump) Warning() *Dump { return d.Orange() }
func (d *Dump) Danger() *Dump  { return d.Red() }
func (d *Dump) Red() *Dump     { return d.Color("red") }
func (d *Dump) Blue() *Dump    { return d.Color("blue") }
func (d *Dump) Green() *Dump   { return d.Color("green") }
func (d *Dump) Orange() *Dump  { return d.Color("orange") }
func (d *Dump) Black() *Dump   { return d.Color("black") }

func Ds(values ...any) *Dump {
	client := New()
	src := callerSource()

	pending := make([]pendingItem, 0, len(values))
	for _, v := range values {
		pending = append(pending, buildItem(v))
	}

	ids := client.sendItems(pending, src)
	client.setLastIDs(ids)

	return &Dump{client: client, ids: ids}
}

func buildItem(v any) pendingItem {
	if isObject(v) {
		return pendingItem{
			itemType: "json",
			value:    v,
			body: map[string]any{
				"string": v,
			},
		}
	}

	val, varType := normalizeScalar(v)
	return pendingItem{
		itemType: "dump",
		value:    v,
		body: map[string]any{
			"dump":             val,
			"original_content": val,
			"variable_type":    varType,
		},
	}
}

func isObject(v any) bool {
	if v == nil {
		return false
	}

	rv := reflect.ValueOf(v)
	for rv.Kind() == reflect.Pointer {
		if rv.IsNil() {
			return false
		}
		rv = rv.Elem()
	}

	switch rv.Kind() {
	case reflect.Map, reflect.Slice, reflect.Array, reflect.Struct:
		return rv.Type() != reflect.TypeOf([]byte(nil))
	default:
		return false
	}
}

func normalizeScalar(v any) (any, string) {
	if v == nil {
		return nil, "null"
	}

	rv := reflect.ValueOf(v)
	for rv.Kind() == reflect.Pointer {
		if rv.IsNil() {
			return nil, "null"
		}
		rv = rv.Elem()
	}

	if rv.Type() == reflect.TypeOf([]byte(nil)) {
		return string(rv.Bytes()), "string"
	}

	switch rv.Kind() {
	case reflect.String:
		return rv.String(), "string"
	case reflect.Bool:
		return rv.Bool(), "boolean"
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return rv.Int(), "number"
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return rv.Uint(), "number"
	case reflect.Float32, reflect.Float64:
		if f := rv.Float(); math.IsNaN(f) || math.IsInf(f, 0) {
			return strconv.FormatFloat(f, 'g', -1, 64), "number"
		}
		return rv.Float(), "number"
	default:
		return fmt.Sprintf("%v", rv.Interface()), "string"
	}
}
