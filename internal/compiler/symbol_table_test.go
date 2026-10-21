package compiler

import "testing"

func TestShadowingRestoresTheOuterSymbol(t *testing.T) {
	tbl := NewSymbolTable()
	outer := tbl.Define("x")
	tbl.EnterBlock()
	inner := tbl.Define("x")
	if got, _ := tbl.Resolve("x"); got != inner || inner.Index == outer.Index {
		t.Errorf("inside the block x should be the new symbol: %+v vs %+v", got, inner)
	}
	tbl.ExitBlock()
	if got, _ := tbl.Resolve("x"); got != outer {
		t.Errorf("after the block x should be the outer symbol again: %+v", got)
	}
}

func TestBlockNamesDisappear(t *testing.T) {
	tbl := NewSymbolTable()
	tbl.EnterBlock()
	tbl.Define("tmp")
	if _, ok := tbl.Resolve("tmp"); !ok {
		t.Error("tmp should be visible inside the block")
	}
	tbl.ExitBlock()
	if _, ok := tbl.Resolve("tmp"); ok {
		t.Error("tmp must not survive its block")
	}
	if tbl.TotalDefinitions() != 1 {
		t.Errorf("slots are never reused, got %d definitions", tbl.TotalDefinitions())
	}
}

func TestIsDeclaredInCurrentScope(t *testing.T) {
	tbl := NewSymbolTable()
	tbl.Define("a")
	if !tbl.IsDeclaredInCurrentScope("a") || tbl.IsDeclaredInCurrentScope("b") {
		t.Error("top level")
	}
	tbl.EnterBlock()
	if tbl.IsDeclaredInCurrentScope("a") {
		t.Error("an outer name is not declared in the inner scope (shadowing is allowed)")
	}
	tbl.Define("b")
	if !tbl.IsDeclaredInCurrentScope("b") {
		t.Error("b is declared in the block")
	}
	tbl.ExitBlock()
	if tbl.IsDeclaredInCurrentScope("b") {
		t.Error("b left with its block")
	}
}

func TestExitBlockWithoutEnterIsSafe(t *testing.T) {
	tbl := NewSymbolTable()
	tbl.Define("a")
	tbl.ExitBlock()
	if _, ok := tbl.Resolve("a"); !ok {
		t.Error("a stray ExitBlock must not remove anything")
	}
}

func TestEnclosedTableResolution(t *testing.T) {
	global := NewSymbolTable()
	g := global.Define("g")
	local := NewEnclosedSymbolTable(global)
	l := local.Define("l")

	if l.Scope != LocalScope || l.Index != 0 {
		t.Errorf("first local: %+v", l)
	}
	if g.Scope != GlobalScope {
		t.Errorf("global: %+v", g)
	}
	if got, ok := local.Resolve("g"); !ok || got != g {
		t.Errorf("a local table should see globals: %+v %v", got, ok)
	}
	if _, ok := global.Resolve("l"); ok {
		t.Error("globals must not see locals")
	}
	// a local with the same name shadows the global
	shadow := local.Define("g")
	if got, _ := local.Resolve("g"); got != shadow || shadow.Scope != LocalScope {
		t.Errorf("shadow: %+v", got)
	}
	if got, _ := global.Resolve("g"); got != g {
		t.Error("shadowing must not change the global")
	}
	if local.IsDeclaredInCurrentScope("g") != true {
		t.Error("g is now declared locally")
	}
}

func TestNamesAndClone(t *testing.T) {
	tbl := NewSymbolTable()
	tbl.Define("a")
	tbl.Define("b")
	names := tbl.Names()
	names[0] = "mutated"
	if tbl.Names()[0] != "a" {
		t.Error("Names must return a copy")
	}

	c := tbl.Clone()
	c.Define("c")
	c.EnterBlock()
	c.Define("d")
	if tbl.TotalDefinitions() != 2 || c.TotalDefinitions() != 4 {
		t.Errorf("counts: %d %d", tbl.TotalDefinitions(), c.TotalDefinitions())
	}
	if _, ok := tbl.Resolve("c"); ok {
		t.Error("clone leaked into the original")
	}

	// cloning in the middle of a block keeps the block bookkeeping
	mid := NewSymbolTable()
	mid.Define("x")
	mid.EnterBlock()
	mid.Define("x")
	cc := mid.Clone()
	cc.ExitBlock()
	if got, _ := cc.Resolve("x"); got.Index != 0 {
		t.Errorf("clone's block exit should restore x: %+v", got)
	}
	if got, _ := mid.Resolve("x"); got.Index != 1 {
		t.Errorf("original untouched: %+v", got)
	}
}
