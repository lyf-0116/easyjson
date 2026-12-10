package tests

import (
	"reflect"
	"testing"

	"github.com/mailru/easyjson"
)

func TestStateNullConsistency(t *testing.T) {
	m := Maps{
		Map:          map[string]string{"old": "old"},
		InterfaceMap: map[string]interface{}{"old": "old"},
		NilMap:       map[string]string{"old": "old"},
		CustomMap:    map[Str]Str{"old": "old"},
	}
	if err := easyjson.Unmarshal([]byte(`{"Map":null,"InterfaceMap":null,"NilMap":null,"CustomMap":null}`), &m); err != nil {
		t.Fatal(err)
	}
	if m.Map != nil || m.InterfaceMap != nil || m.NilMap != nil || m.CustomMap != nil {
		t.Fatalf("maps were not cleared by null: %#v", m)
	}

	topLevelMap := MapStringString{"old": "old"}
	if err := easyjson.Unmarshal([]byte(`null`), &topLevelMap); err != nil {
		t.Fatal(err)
	}
	if topLevelMap != nil {
		t.Fatalf("top-level map was not cleared by null: %#v", topLevelMap)
	}

	s := Slices{
		IntSlice:      []int{1},
		EmptyIntSlice: []int{2},
		NilIntSlice:   []int{3},
	}
	if err := easyjson.Unmarshal([]byte(`{"IntSlice":null,"EmptyIntSlice":null,"NilIntSlice":null}`), &s); err != nil {
		t.Fatal(err)
	}
	if s.IntSlice != nil || s.EmptyIntSlice != nil || s.NilIntSlice != nil {
		t.Fatalf("slices were not cleared by null: %#v", s)
	}

	a := Arrays{IntArray: [5]int{1, 2, 3, 4, 5}}
	if err := easyjson.Unmarshal([]byte(`{"IntArray":null}`), &a); err != nil {
		t.Fatal(err)
	}
	if a.IntArray != [5]int{1, 2, 3, 4, 5} {
		t.Fatalf("array changed by null: %#v", a.IntArray)
	}

	p := PrimitiveTypes{String: "old", Ptr: &str}
	if err := easyjson.Unmarshal([]byte(`{"String":null,"Ptr":null}`), &p); err != nil {
		t.Fatal(err)
	}
	if p.String != "old" || p.Ptr != nil {
		t.Fatalf("unexpected scalar/pointer null result: %#v", p)
	}
}

func TestStateMapReuseDoesNotLeak(t *testing.T) {
	var m Maps
	if err := easyjson.Unmarshal([]byte(`{"Map":{"old":"old"},"InterfaceMap":{"old":1}}`), &m); err != nil {
		t.Fatal(err)
	}
	if err := easyjson.Unmarshal([]byte(`{"Map":{"new":"new"},"InterfaceMap":{}}`), &m); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(m.Map, map[string]string{"new": "new"}) {
		t.Fatalf("map leaked old keys: %#v", m.Map)
	}
	if !reflect.DeepEqual(m.InterfaceMap, map[string]interface{}{}) {
		t.Fatalf("interface map leaked old keys: %#v", m.InterfaceMap)
	}
}

func TestStateCustomNilableNullCleared(t *testing.T) {
	r := Raw{Field: easyjson.RawMessage(`{"old":true}`)}
	if err := easyjson.Unmarshal([]byte(`{"Field":null}`), &r); err != nil {
		t.Fatal(err)
	}
	if r.Field != nil {
		t.Fatalf("custom unmarshaler slice field was not cleared by null: %q", r.Field)
	}
}

func TestStateUnknownFieldsReset(t *testing.T) {
	var s StructWithUnknownsProxy
	if err := easyjson.Unmarshal([]byte(`{"Field1":"a","stale":1,"keep":2}`), &s); err != nil {
		t.Fatal(err)
	}
	if err := easyjson.Unmarshal([]byte(`{"Field1":"b"}`), &s); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(s, StructWithUnknownsProxy{Field1: "b"}) {
		t.Fatalf("unknown field state was retained: %#v", s)
	}
	data, err := s.MarshalJSON()
	if err != nil {
		t.Fatal(err)
	}
	want := `{"Field1":"b"}`
	if string(data) != want {
		t.Fatalf("marshal after second decode = %s; want %s", data, want)
	}
}

func TestStateNullDoesNotZeroOmitEmpty(t *testing.T) {
	v := OmitEmptyDefault{Field: "old"}
	if err := easyjson.Unmarshal([]byte(`{"Field":null}`), &v); err != nil {
		t.Fatal(err)
	}
	data, err := v.MarshalJSON()
	if err != nil {
		t.Fatal(err)
	}
	want := `{"Field":"old","s":"","Str2":""}`
	if string(data) != want {
		t.Fatalf("marshal after null = %s; want %s", data, want)
	}
}

func TestStateRequiredAndOmitEmpty(t *testing.T) {
	var v RequiredOptionalMap
	if err := easyjson.Unmarshal([]byte(`{"req_map":null,"oe_map":{"1":"old"}}`), &v); err != nil {
		t.Fatal(err)
	}
	if v.ReqMap != nil || !reflect.DeepEqual(v.OmitEmptyMap, map[int]string{1: "old"}) {
		t.Fatalf("null maps not cleared: %#v", v)
	}
	if err := easyjson.Unmarshal([]byte(`{"req_map":null,"oe_map":null}`), &v); err != nil {
		t.Fatal(err)
	}
	if v.OmitEmptyMap != nil {
		t.Fatalf("omitempty map not cleared: %#v", v)
	}
	data, err := v.MarshalJSON()
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != `{"req_map":null,"noe_map":null}` {
		t.Fatalf("unexpected marshal output: %s", data)
	}
}
