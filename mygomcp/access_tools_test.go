package mygomcp

import (
	"go/constant"
	"go/types"
	"testing"

	"golang.org/x/tools/go/packages"
)

// TestRoleNamesComplete reads the ui package's own constants, so a role that a
// MyGo upgrade adds fails here instead of being reported as role_N.
func TestRoleNamesComplete(t *testing.T) {
	loaded, err := packages.Load(&packages.Config{Context: t.Context(), Mode: packages.NeedName | packages.NeedTypes}, "github.com/auron-labs/mygo/ui")
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded) != 1 || len(loaded[0].Errors) != 0 {
		t.Fatalf("load the ui package: %v", loaded)
	}
	scope := loaded[0].Types.Scope()
	roleType := scope.Lookup("AccessRole")
	if roleType == nil {
		t.Fatal("ui.AccessRole not found")
	}
	roles, last := 0, int64(0)
	for _, name := range scope.Names() {
		c, ok := scope.Lookup(name).(*types.Const)
		// RoleNone drops an element from the accessibility tree, so no element reports it.
		if !ok || name == "RoleNone" || !c.Exported() || !types.Identical(c.Type(), roleType.Type()) {
			continue
		}
		value, exact := constant.Int64Val(c.Val())
		if !exact {
			t.Fatalf("ui.%s is not an integer", name)
		}
		roles, last = roles+1, max(last, value)
		if value >= int64(len(roleNames)) || roleNames[value] == "" {
			t.Errorf("ui.%s (%d) has no name", name, value)
		}
	}
	if roles == 0 {
		t.Fatal("no ui.AccessRole constants found")
	}
	if len(roleNames) != int(last)+1 {
		t.Errorf("roleNames has %d entries, the last ui role is %d", len(roleNames), last)
	}
}

func TestAccessTool(t *testing.T) {
	s := testService(t, demoFixture("one", 1))
	cs := testClient(t, s)
	id := s.sessions[0].id
	obs := inspect(t, cs, id)
	var all accessInfo
	callTool(t, cs, "mygo_access", accessInput{SessionID: id}, &all)
	if all.SessionID != id || all.Matches == 0 || all.Matches != len(all.Elements) || all.Truncated {
		t.Fatal("expected a nonempty accessibility tree", all)
	}
	var buttons accessInfo
	callTool(t, cs, "mygo_access", accessInput{SessionID: id, Role: "button", Name: "Edit"}, &buttons)
	if buttons.Matches == 0 {
		t.Fatal("Edit button not found", all)
	}
	for _, e := range buttons.Elements {
		if e.Role != "button" || e.Name != "Edit" || e.Bounds.Width <= 0 || e.Bounds.Height <= 0 {
			t.Fatal("unexpected filtered element", e)
		}
	}
	var none accessInfo
	callTool(t, cs, "mygo_access", accessInput{SessionID: id, Name: "does not exist"}, &none)
	if none.Matches != 0 || none.Elements == nil || len(none.Elements) != 0 {
		t.Fatal("expected no matches", none)
	}
	toolError(t, cs, "mygo_access", accessInput{SessionID: id, Role: "nope"})
	toolError(t, cs, "mygo_access", accessInput{})
	// Reading the tree must not supersede the observation.
	callTool(t, cs, "mygo_click_label", clickLabelInput{id, obs.ObservationID, "Edit"}, nil)
}
