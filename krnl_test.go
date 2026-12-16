package krnlgo

import "testing"

func TestKrnlGO(t *testing.T) {
	rt := NewServiceRuntime()
	rt.Register("auth", map[string]any{"version": "0.1.0"})
	if _, ok := rt.Resolve("auth"); !ok {
		t.Fatal("Resolve failed")
	}
	rt.SetState("ready", true)
	if v, ok := rt.GetState("ready"); !ok || v != true {
		t.Fatal("GetState failed")
	}
	if len(rt.Events()) != 1 || rt.Events()[0] != "register:auth" {
		t.Fatal("Events mismatch")
	}
}
