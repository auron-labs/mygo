package uimigrate

import (
	"go/ast"
	"go/token"
	"path/filepath"
	"strconv"
	"strings"
)

const onevraPath = "github.com/auron-labs/mygo/onevra"

// onevraSignalParams are the parameter positions of exported Onevra
// functions whose current parameter is a *ui.Signal[T], keyed by package
// path and function name. They are data, not imports: uimigrate must not
// depend on Onevra. TestOnevraSignalParams parses Onevra's source and
// keeps this table complete.
var onevraSignalParams = map[string][]int{
	"github.com/auron-labs/mygo/onevra/components.AlertDialog":           {0},
	"github.com/auron-labs/mygo/onevra/components.Breadcrumbs":           {1},
	"github.com/auron-labs/mygo/onevra/components.Calendar":              {0},
	"github.com/auron-labs/mygo/onevra/components.CalendarPicker":        {0},
	"github.com/auron-labs/mygo/onevra/components.Checkbox":              {0},
	"github.com/auron-labs/mygo/onevra/components.Collapsible":           {1},
	"github.com/auron-labs/mygo/onevra/components.ColorPicker":           {0},
	"github.com/auron-labs/mygo/onevra/components.ColorView":             {0},
	"github.com/auron-labs/mygo/onevra/components.Dialog":                {0},
	"github.com/auron-labs/mygo/onevra/components.HoldToConfirm":         {0},
	"github.com/auron-labs/mygo/onevra/components.ImageCompare":          {0},
	"github.com/auron-labs/mygo/onevra/components.NativeSelect":          {0},
	"github.com/auron-labs/mygo/onevra/components.NumberInput":           {0},
	"github.com/auron-labs/mygo/onevra/components.Popover":               {1},
	"github.com/auron-labs/mygo/onevra/components.Radio":                 {0},
	"github.com/auron-labs/mygo/onevra/components.Rating":                {0},
	"github.com/auron-labs/mygo/onevra/components.Select":                {0},
	"github.com/auron-labs/mygo/onevra/components.Slider":                {0},
	"github.com/auron-labs/mygo/onevra/components.Split":                 {0},
	"github.com/auron-labs/mygo/onevra/components.SplitPercent":          {0},
	"github.com/auron-labs/mygo/onevra/components.Stepper":               {1},
	"github.com/auron-labs/mygo/onevra/components.Switch":                {0},
	"github.com/auron-labs/mygo/onevra/components.Tabs":                  {0},
	"github.com/auron-labs/mygo/onevra/components.TabsWith":              {0},
	"github.com/auron-labs/mygo/onevra/components.TabsWithLeading":       {0},
	"github.com/auron-labs/mygo/onevra/components.TagInput":              {0},
	"github.com/auron-labs/mygo/onevra/components.TextBox":               {0},
	"github.com/auron-labs/mygo/onevra/components.TimePicker":            {0},
	"github.com/auron-labs/mygo/onevra/components.ToggleButton":          {0},
	"github.com/auron-labs/mygo/onevra/components.TreeItem":              {1},
	"github.com/auron-labs/mygo/onevra/components.TreeItemWithLeading":   {1},
	"github.com/auron-labs/mygo/onevra/components/chat.Composer":         {0},
	"github.com/auron-labs/mygo/onevra/components/chat.GlassComposer":    {1},
	"github.com/auron-labs/mygo/onevra/components/command.CommandDialog": {0},
}

// onevraImports returns the names a file imports Onevra's packages with,
// keyed by that name.
func onevraImports(f *ast.File) map[string]string {
	imports := map[string]string{}
	for _, im := range f.Imports {
		path, _ := strconv.Unquote(im.Path.Value)
		if path != onevraPath && !strings.HasPrefix(path, onevraPath+"/") {
			continue
		}
		name := filepath.Base(path)
		if im.Name != nil {
			name = im.Name.Name
		}
		if name != "_" && name != "." {
			imports[name] = path
		}
	}
	return imports
}

// onevraSignalArgs leaves a TODO where an argument of the form &x goes to
// a Onevra parameter that is now a signal. The migration does not rewrite
// x: what it means in the old component is for the app to decide.
func (m *migration) onevraSignalArgs(call *ast.CallExpr, fun ast.Expr) {
	sel, ok := fun.(*ast.SelectorExpr)
	if !ok {
		return
	}
	id, ok := sel.X.(*ast.Ident)
	if !ok || id.Obj != nil {
		return
	}
	path, ok := m.onevra[id.Name]
	if !ok {
		return
	}
	positions := onevraSignalParams[path+"."+sel.Sel.Name]
	if len(positions) == 0 {
		return
	}
	offset := 0
	if len(call.Args) != 0 && (m.isContext(call.Args[0]) || m.isContextKey(call.Args[0])) {
		offset = 1 // the context old Onevra constructors took
	}
	for _, position := range positions {
		at := position + offset
		if at >= len(call.Args) {
			continue
		}
		u, ok := call.Args[at].(*ast.UnaryExpr)
		if !ok || u.Op != token.AND {
			continue
		}
		if _, composite := u.X.(*ast.CompositeLit); composite {
			continue
		}
		m.todo(call, sel.Sel.Name+" takes a *ui.Signal[T] in 1.0, not a pointer: keep "+exprString(u.X)+" in a signal and pass it")
	}
}
