package goja

import (
	ct "context"
	"testing"
)

func TestContextValueHelpers(t *testing.T) {
	r := New()

	// A fresh runtime has no values.
	if v, ok := r.GetContextValue("missing"); ok || v != nil {
		t.Fatalf("GetContextValue on empty runtime = %v, %v; want nil, false", v, ok)
	}
	if vals := r.GetContextValues(); len(vals) != 0 {
		t.Fatalf("GetContextValues on empty runtime = %v; want empty", vals)
	}
	// Removing from an empty runtime must not panic.
	r.RemoveContextValue("missing")

	r.SetContextValue("a", 1)
	r.SetContextValue("b", "two")
	r.SetContextValue("nil", nil)

	if v, ok := r.GetContextValue("a"); !ok || v != 1 {
		t.Fatalf("GetContextValue(a) = %v, %v; want 1, true", v, ok)
	}
	// A stored nil is present, unlike a missing key.
	if v, ok := r.GetContextValue("nil"); !ok || v != nil {
		t.Fatalf("GetContextValue(nil) = %v, %v; want nil, true", v, ok)
	}
	if _, ok := r.GetContextValue("missing"); ok {
		t.Fatal("GetContextValue(missing) reported a value")
	}

	// Overwrite replaces the value.
	r.SetContextValue("a", 3)
	if v, _ := r.GetContextValue("a"); v != 3 {
		t.Fatalf("GetContextValue(a) after overwrite = %v; want 3", v)
	}

	vals := r.GetContextValues()
	if len(vals) != 3 || vals["a"] != 3 || vals["b"] != "two" {
		t.Fatalf("GetContextValues = %v", vals)
	}

	// The copy is independent of the runtime's map in both directions.
	vals["a"] = "changed"
	vals["c"] = "added"
	delete(vals, "b")
	if v, _ := r.GetContextValue("a"); v != 3 {
		t.Fatalf("changing the copy changed the runtime: a = %v", v)
	}
	if _, ok := r.GetContextValue("c"); ok {
		t.Fatal("adding to the copy added to the runtime")
	}
	if _, ok := r.GetContextValue("b"); !ok {
		t.Fatal("deleting from the copy deleted from the runtime")
	}
	r.SetContextValue("d", 4)
	if _, ok := vals["d"]; ok {
		t.Fatal("setting on the runtime changed an earlier copy")
	}

	r.RemoveContextValue("b")
	if _, ok := r.GetContextValue("b"); ok {
		t.Fatal("RemoveContextValue(b) left the value")
	}
	r.RemoveContextValue("missing") // no-op

	// The helpers drive what Go functions see in their context.
	var seen map[string]interface{}
	if err := r.Set("probe", func(ctx ct.Context) {
		seen = map[string]interface{}{}
		for _, k := range []string{"a", "b", "d", "nil"} {
			seen[k] = ctx.Value(k)
		}
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := r.RunString(`probe()`); err != nil {
		t.Fatal(err)
	}
	if seen["a"] != 3 || seen["d"] != 4 || seen["b"] != nil {
		t.Fatalf("Go function saw context values %v", seen)
	}
}
