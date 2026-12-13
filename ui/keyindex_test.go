package ui

import (
	"bytes"
	"log"
	"os"
	"strings"
	"testing"
)

// A key given twice under one parent is told as elements come and go
// after its siblings were keyed: an element shown later with a sibling's
// key, through the group of its Show, is; one taking the key of the
// element it replaces is not.
func TestKeyGivenTwiceAsElementsChange(t *testing.T) {
	var out bytes.Buffer
	log.SetOutput(&out)
	defer log.SetOutput(os.Stderr)
	again, swap := NewSignal(false), NewSignal(false)
	tt := NewTester(func() {
		Column().Children(func() {
			Row().Key("a")
			Text("b").Key("b")
			Show(swap, func() { Row().Key("c") }, func() { Text("c").Key("c") })
			Show(again, func() { Row().Key("a") })
		})
	}, 100, 100)
	swap.Set(true)
	tt.Frame()
	if s := out.String(); s != "" {
		t.Fatalf("keys given once logged %q", s)
	}
	again.Set(true)
	tt.Frame()
	if s := out.String(); !strings.Contains(s, "key a given twice") || strings.Contains(s, "key c") {
		t.Errorf("a key shown again logged %q", s)
	}
}

// A keyed node moved under a parent whose keys were looked through counts
// among its keys, as one inside a group moved there does.
func TestKeyedNodeMovedCountsAmongSiblings(t *testing.T) {
	var col nodeID
	tt := NewTester(func() {
		el := Column().Children(func() { Row().Key("a") })
		col = el.id
	}, 100, 100)
	e := tt.e
	probe := e.alloc(kindGroup)
	e.insert(col, probe, 0)
	if e.siblingKeyed(probe, "b") {
		t.Fatal(`no sibling has the key "b" yet`)
	}
	moved, group := e.alloc(kindGroup), e.alloc(kindGroup)
	e.setNodeKey(moved, "b")
	e.insert(group, moved, 0)
	e.insert(col, group, 0)
	if !e.siblingKeyed(probe, "b") {
		t.Error(`the key "b" moved in with a group is not found`)
	}
}
