package uimigrate

import (
	"go/ast"
	"go/token"
)

const onevraPath = "github.com/auron-labs/mygo/onevra/components"

// onevraSignals gives, for each function of Onevra that binds a signal, the
// index of that parameter, by import path.
var onevraSignals = map[string]map[string]int{
	onevraPath: {
		"AlertDialog": 0, "Breadcrumbs": 1, "Calendar": 0, "CalendarPicker": 0, "Checkbox": 0,
		"Collapsible": 1, "ColorPicker": 0, "ColorView": 0, "Dialog": 0, "HoldToConfirm": 0,
		"ImageCompare": 0, "NativeSelect": 0, "NumberInput": 0, "Popover": 1, "Radio": 0,
		"Rating": 0, "Select": 0, "Slider": 0, "Split": 0, "SplitPercent": 0, "Stepper": 1,
		"Switch": 0, "Tabs": 0, "TabsWith": 0, "TabsWithLeading": 0, "TagInput": 0,
		"TextBox": 0, "TimePicker": 0, "ToggleButton": 0, "TreeItem": 1, "TreeItemWithLeading": 1,
	},
	onevraPath + "/chat":    {"Composer": 0, "GlassComposer": 1},
	onevraPath + "/command": {"CommandDialog": 0},
}

// onevraArgs leaves a TODO at a call of Onevra given a pointer where it
// binds a signal.
func (m *migration) onevraArgs(call *ast.CallExpr) {
	fun := call.Fun
	if ix, ok := fun.(*ast.IndexExpr); ok {
		fun = ix.X
	}
	sel, ok := fun.(*ast.SelectorExpr)
	if !ok {
		return
	}
	pkg, ok := sel.X.(*ast.Ident)
	if !ok || pkg.Obj != nil {
		return
	}
	for path, funcs := range onevraSignals {
		i, ok := funcs[sel.Sel.Name]
		if !ok || i >= len(call.Args) || importName(m.f, path) != pkg.Name {
			continue
		}
		if u, ok := call.Args[i].(*ast.UnaryExpr); ok && u.Op == token.AND {
			if _, lit := u.X.(*ast.CompositeLit); !lit {
				m.todo(call, pkg.Name+"."+sel.Sel.Name+" takes a signal in 1.0, not a pointer: keep "+exprString(u.X)+" in a *ui.Signal and pass it")
			}
		}
	}
}
