package ui

import (
	"strconv"
	"testing"
)

// benchKeyedRows rebuilds n keyed rows in a column, each row given its key
// with Element.Key, which checks that none of its siblings has it.
func benchKeyedRows(b *testing.B, n int) {
	ids := make([]string, n)
	for i := range ids {
		ids[i] = "row-" + strconv.Itoa(i)
	}
	gen := NewSignal(0)
	t := NewTester(func() {
		Column().Children(func() {
			Dynamic(func() {
				gen.Get()
				for _, id := range ids {
					Row().Key(id)
				}
			})
		})
	}, 400, 400)
	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		gen.Set(i + 1)
		t.Frame()
	}
}

func BenchmarkKeyedRows1000(b *testing.B) { benchKeyedRows(b, 1000) }
func BenchmarkKeyedRows4000(b *testing.B) { benchKeyedRows(b, 4000) }
