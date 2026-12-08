package chart

import (
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/auron-labs/mygo/i18n"
	"github.com/auron-labs/mygo/onevra/internal/l10n"
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// splitModel is the slices of a split bar and the shares they take.
type splitModel struct {
	data []Slice
	split
}

// SplitBar draws one bar divided into the shares of the visible slices, for
// part-to-whole splits of about two to eight categories. Options.Label titles
// the bar and names it; Description is a line under the title, and a readout
// beside them shows the total or the highlighted slice's value and share.
// FormatValue writes values, unit included (nil writes grouped numbers);
// shares are percentages with one decimal. PlotHeight is the bar's thickness
// (default 32 DIPs); labels that do not fit inside their segment move to a
// lane under it on leader lines. Detail replaces the readout.
//
// State.Index is the highlighted slice in input order, set by hover, arrow
// keys, Home/End and legend hover; Escape clears it. State.Hidden records
// slices the legend, Enter or Space switched off, keyed by Slice.ID; the last
// visible slice cannot be switched off. Invalid and non-positive slices are
// omitted. Segment edges follow a spring, which AnimationDuration sets (zero
// uses MyGo's smooth spring, negative disables motion), and figures roll as
// they change. The total's name and refusal message come from the onevra
// catalog. Give it a signal, memo or function as its slices to change them.
func SplitBar[V slicesSource](state *State, data V, opts Options) ui.Element {
	e, _ := newSplitBar(state, slicesOf(data), opts)
	return e
}

// newSplitBar makes a split bar, and returns with it where its segment
// edges are now, as fractions of the bar.
func newSplitBar(state *State, read func() []Slice, opts Options) (ui.Element, func() []float64) {
	c := ui.Current()
	e, state := frame(state)
	words := l10n.In(c.Locale())
	locale := c.Locale()
	if locale == "" {
		locale = "en"
	}
	thickness := splitThickness(opts)
	formatValue := func(v float64) string {
		if !finite(v) {
			return "—"
		}
		if opts.FormatValue != nil {
			return opts.FormatValue(v)
		}
		return i18n.FormatNumber(locale, v, i18n.NumberOptions{})
	}
	percent := func(share float64) string {
		return i18n.FormatNumber(locale, share, i18n.NumberOptions{Percent: true, MinFractionDigits: 1, MaxFractionDigits: 1})
	}
	target := ui.NewMemoFunc(func() splitModel {
		data := read()
		return splitModel{data, prepareSplit(data, state.Hidden.Get())}
	}, nil)
	hasSlices := ui.NewMemo(func() bool { return len(target.Get().indices) > 0 })
	highlighted := ui.NewMemo(func() bool {
		i, m := state.Index.Get(), target.Get()
		return slices.Contains(m.indices, i)
	})
	describeSlice := func(i int) string {
		m := target.Peek()
		j := slices.Index(m.indices, i)
		return m.data[i].Label + " " + percent(m.shares[j]) + ", " + formatValue(m.data[i].Value)
	}

	// The segments, their labels and the lane under the bar are laid out for
	// the bar's width, then show as a motion moves them to that layout.
	width := ui.NewSignal(float32(0))
	layout := ui.NewMemoFunc(func() splitLayout {
		m := target.Get()
		return layoutSplit(c.Theme(), m, slices.Index(m.indices, state.Index.Get()), width.Get(), thickness, percent)
	}, nil)
	var cur splitLayout
	rowOf := map[string]int{} // outside label rows by slice ID, kept while a label fades out
	motion := newMotion()
	anim, animated := splitAnimation(opts)
	ui.WatchFunc(layout.Get, func(l, _ splitLayout) {
		cur = l
		for k, j := range l.outside {
			rowOf[l.ids[j]] = l.rows[k]
		}
		keys, values := l.vector()
		motion.retargetKeyed(keys, values, anim, !animated, nil)
	}, nil)
	ui.WatchFunc(target.Get, func(m, _ splitModel) {
		if j := slices.Index(m.indices, state.Index.Peek()); j < 0 || !m.visible[j] {
			state.Index.Set(-1)
		}
	}, nil)
	edges := func() []float64 { return cur.edges(motion.sample()) }

	shakes := map[string]func(){}
	// toggle switches a slice off or back on, refusing to hide the last one.
	toggle := func(i int) {
		m := target.Peek()
		j := slices.Index(m.indices, i)
		if j < 0 {
			return
		}
		id := m.data[i].ID
		if m.visible[j] && m.count == 1 {
			if shake := shakes[id]; shake != nil {
				shake()
			}
			c.Announce(words.Text("chartKeepOneSegment"))
			return
		}
		hidden := maps.Clone(state.Hidden.Peek())
		if hidden == nil {
			hidden = make(map[string]bool)
		}
		hidden[id] = m.visible[j]
		state.Hidden.Set(hidden)
		if m.visible[j] {
			if state.Index.Peek() == i {
				state.Index.Set(-1)
			}
			c.Announce(m.data[i].Label + " " + words.Text("chartOff"))
		} else {
			c.Announce(m.data[i].Label)
		}
	}

	e.Children(func() {
		ui.Show(hasSlices, func() {
			splitHeader(opts, func() {
				if opts.Detail != nil {
					ui.Dynamic(func() {
						m, i := target.Get(), state.Index.Get()
						selection := Selection{Index: -1}
						if slices.Contains(m.indices, i) {
							sl := m.data[i]
							selection = Selection{Index: i, Label: sl.Label, Values: []Value{{sl.ID, sl.Label, sl.Value, colorIn(c.Theme(), i, sl.Color)}}}
						}
						opts.Detail(selection)
					})
					return
				}
				splitReadout(target, state.Index, highlighted, words.Text("chartTotal"), formatValue, percent)
			})
			ui.Column().Style(s.Width(s.Fill), s.MinWidth(0)).Children(func() {
				bar := ui.Box().Style(s.Width(s.Fill), s.MinWidth(0), s.Height(thickness),
					themed(func(t *ui.Theme) s.Attr { return s.Radius(min(thickness/2, t.Radius*1.5)) }))
				barSize := bar.Size()
				ui.Watch(func() float32 { return barSize.Get().Width }, func(w, _ float32) { width.Set(w) })
				bar.Label(opts.Label).Description(func() string { return target.Get().summary(percent) })
				sel := newSelection(state.Index,
					func() []int {
						m := target.Get()
						var order []int
						for j, i := range m.indices {
							if m.visible[j] {
								order = append(order, i)
							}
						}
						return order
					},
					func(x, _ float32) int {
						w := bar.LayoutBounds().W
						m, edges := target.Peek(), edges()
						if w <= 0 || len(edges) != len(m.indices) {
							return -1
						}
						start := 0.0
						for j, end := range edges {
							if m.visible[j] && float64(x/w) >= start && float64(x/w) < end {
								return m.indices[j]
							}
							start = end
						}
						return -1
					},
					describeSlice)
				sel.arrows = true
				sel.attach(bar)
				bar.OnKey(func(k ui.KeyEvent) bool {
					if k.Mods != 0 || k.Key != ui.KeyEnter && k.Key != ui.KeySpace {
						return false
					}
					toggle(state.Index.Peek())
					return true
				})
				bar.Draw(func(p *ui.Painter, r ui.Rect) { drawSplitBar(p, r, cur, motion.sample()) })
				lane := ui.Box().Style(s.Width(s.Fill), s.MinWidth(0), s.Height(func() float32 {
					motion.follow()
					return max(0, cur.laneHeight(motion.sample()))
				}))
				lane.Draw(func(p *ui.Painter, r ui.Rect) { drawSplitLane(p, r, thickness, cur, motion.sample(), rowOf) })
				ui.Effect(func() {
					motion.follow()
					state.Index.Get()
					bar.Repaint()
					lane.Repaint()
				})
			})
			if !opts.HideLegend {
				splitLegend(target, state, shakes, percent, words.Text("chartOff"), toggle)
			}
		}, func() {
			splitHeader(opts, func() {})
			o := opts
			o.PlotHeight = thickness * 2
			empty(o)
		})
	})
	return e, edges
}

// split holds the valid slices in input order with their visible shares.
type split struct {
	indices []int
	visible []bool
	shares  []float64 // of the visible total; zero when hidden
	total   float64
	count   int
}

func prepareSplit(data []Slice, hidden map[string]bool) split {
	var sp split
	largest := 0.0
	for i, sl := range data {
		if finite(sl.Value) && sl.Value > 0 {
			sp.indices = append(sp.indices, i)
			sp.visible = append(sp.visible, !hidden[sl.ID])
			largest = max(largest, sl.Value)
		}
	}
	// Scale by the largest value so the sum of shares stays finite.
	sum := 0.0
	sp.shares = make([]float64, len(sp.indices))
	for j, i := range sp.indices {
		if sp.visible[j] {
			sp.shares[j] = data[i].Value / largest
			sum += sp.shares[j]
			sp.total += data[i].Value
			sp.count++
		}
	}
	for j := range sp.shares {
		if sum > 0 {
			sp.shares[j] /= sum
		}
	}
	return sp
}

func (m splitModel) summary(percent func(float64) string) string {
	var parts []string
	for j, i := range m.indices {
		if m.visible[j] {
			parts = append(parts, m.data[i].Label+" "+percent(m.shares[j]))
		}
	}
	return strings.Join(parts, ", ")
}

func splitThickness(opts Options) float32 {
	if opts.PlotHeight > 0 {
		return opts.PlotHeight
	}
	return 32
}

func splitAnimation(opts Options) (ui.Animation, bool) {
	switch {
	case opts.AnimationDuration < 0:
		return ui.Animation{}, false
	case opts.AnimationDuration > 0:
		return ui.Animation{Spring: ui.SpringOptions{Duration: opts.AnimationDuration}}, true
	}
	return ui.Smooth, true
}

// Label modes inside a segment.
const (
	labelOutside = iota
	labelShare
	labelFull
)

// splitTargets widens the active segment by 4.5% of the bar, or enough for
// its label, while the others give way proportionally.
func splitTargets(shares []float64, active int, need float64) []float64 {
	targets := slices.Clone(shares)
	if active < 0 || shares[active] >= 1 {
		return targets
	}
	w := shares[active]
	grown := max(w+.045, min(need, .5))
	grown = min(grown, max(w, .9))
	k := (1 - grown) / (1 - w)
	for j := range targets {
		targets[j] *= k
	}
	targets[active] = grown
	return targets
}

// splitOutside places labels that do not fit on a lane under the bar, pushed
// apart within their rows so they never overlap, with S-shaped leader lines
// to their segments.
func splitOutside(p *ui.Painter, t *ui.Theme, bar ui.Rect, edges []float64, widths []float32, rowOf []int, fades, dims []float32, names, shares []string, size, leader, spacing, rowH float32) {
	type placed struct {
		j        int
		cx, x, w float32
	}
	rows := map[int][]placed{}
	start := 0.0
	for j := range edges {
		if fades[j] > .01 {
			cx := bar.X + float32(start+edges[j])/2*bar.W
			rows[rowOf[j]] = append(rows[rowOf[j]], placed{j, cx, cx - widths[j]/2, widths[j]})
		}
		start = edges[j]
	}
	top := bar.Y + bar.H
	for row, labels := range rows {
		for k := range labels {
			if k > 0 {
				labels[k].x = max(labels[k].x, labels[k-1].x+labels[k-1].w+spacing)
			}
			labels[k].x = max(labels[k].x, bar.X)
		}
		for k := len(labels) - 1; k >= 0; k-- {
			limit := bar.X + bar.W - labels[k].w
			if k < len(labels)-1 {
				limit = min(limit, labels[k+1].x-spacing-labels[k].w)
			}
			labels[k].x = max(min(labels[k].x, limit), bar.X)
		}
		y := top + leader + float32(row)*rowH
		for _, l := range labels {
			a := fades[l.j] * dims[l.j]
			var path ui.Path
			end, mid := l.x+l.w/2, top+(y-top)/2
			path.MoveTo(l.cx, top+2).CubeTo(l.cx, mid, end, mid, end, y-2)
			p.StrokePath(&path, 1, t.TextMuted.Alpha(.5*a))
			p.RichText(l.x, y, 0, outsideSpans(t, names[l.j], shares[l.j], size, a)...)
		}
	}
}

func outsideSpans(t *ui.Theme, name, share string, size, alpha float32) []ui.Span {
	return []ui.Span{
		{Text: name + " ", Style: s.Of(s.FontSize(size), s.TextColor(t.TextMuted.Alpha(alpha)))},
		{Text: share, Style: s.Of(s.FontSize(size), s.FontWeight(600), s.FontFeatures("tnum"), s.TextColor(t.Text.Alpha(alpha)))},
	}
}

// faded returns c with its alpha multiplied by k, and whether it paints
// anything: a span whose alpha rounds to zero takes the theme's text color
// instead, which would flash a fading label in that color.
func faded(c s.Color, k float32) (s.Color, bool) {
	c = c.Alpha(k)
	return c, c.A > 0
}

// contrastText picks dark or light text for a segment color.
func contrastText(c s.Color) s.Color {
	lum := (.2126*float64(c.R) + .7152*float64(c.G) + .0722*float64(c.B)) / 255
	if lum > .6 {
		return s.Hex("#141414")
	}
	return s.Hex("#ffffff")
}

// splitLayout is where a split bar's segments and labels go for its width:
// the numbers its motion moves to, and what drawing them needs.
type splitLayout struct {
	splitModel
	ids           []string
	names, shares []string
	nameW, shareW []float32
	outW          []float32
	modes         []int
	targets       []float64
	// outside lists the segments whose labels go in the lane, and rows the
	// rows of that lane they take.
	outside []int
	rows    []int
	lane    float32
	// highlight is the position of the highlighted segment, or -1, and width
	// the bar's.
	highlight int
	width     float32

	size, pad, gapW, leader, spacing, rowGap, lineH, radius float32
}

func layoutSplit(t *ui.Theme, m splitModel, active int, width, thickness float32, percent func(float64) string) splitLayout {
	l := splitLayout{splitModel: m, highlight: active, width: width, size: t.FontSize - 1, pad: t.Space(2), gapW: t.Space(1.5),
		leader: t.Space(4), spacing: t.Space(3), rowGap: t.Space(1), radius: min(thickness/2, t.Radius*1.5)}
	n := len(m.indices)
	l.ids, l.names, l.shares = make([]string, n), make([]string, n), make([]string, n)
	l.nameW, l.shareW, l.outW = make([]float32, n), make([]float32, n), make([]float32, n)
	need := 0.0
	for j, i := range m.indices {
		l.ids[j], l.names[j], l.shares[j] = m.data[i].ID, m.data[i].Label, percent(m.shares[j])
		l.nameW[j], _ = measure(t, ui.Span{Text: l.names[j], Style: s.Of(s.FontSize(l.size), s.FontWeight(600))})
		l.shareW[j], _ = measure(t, ui.Span{Text: l.shares[j], Style: s.Of(s.FontSize(l.size), s.FontFeatures("tnum"))})
		if j == active && width > 0 {
			need = float64((l.nameW[j] + l.gapW + l.shareW[j] + 2*l.pad + 1) / width)
		}
	}
	l.targets = splitTargets(m.shares, active, need)
	l.modes = make([]int, n)
	for j := range m.indices {
		w := float32(l.targets[j]) * width
		switch {
		case !m.visible[j] || width <= 0:
		case w >= l.nameW[j]+l.gapW+l.shareW[j]+2*l.pad:
			l.modes[j] = labelFull
		case w >= l.shareW[j]+2*l.pad:
			l.modes[j] = labelShare
		default:
			l.modes[j] = labelOutside
			l.outside = append(l.outside, j)
		}
	}
	_, l.lineH = measure(t, ui.Span{Text: "0", Style: s.FontSize(l.size)})
	// Outside labels share as few rows as hold them, alternating between rows.
	total := float32(0)
	for j := range m.indices {
		l.outW[j], _ = measure(t, outsideSpans(t, l.names[j], l.shares[j], l.size, 1)...)
	}
	for _, j := range l.outside {
		total += l.outW[j]
	}
	rows := 1
	for rows < len(l.outside) && total+l.spacing*float32(len(l.outside)-rows) > float32(rows)*width {
		rows++
	}
	l.rows = make([]int, len(l.outside))
	for k := range l.outside {
		l.rows[k] = k % rows
	}
	if len(l.outside) > 0 {
		l.lane = l.leader + float32(rows)*(l.lineH+l.rowGap)
	}
	return l
}

// vector flattens what the layout moves to into the numbers a motion moves:
// for each segment where its edge ends, how much of its name shows, how
// bright it is and how much its outside label shows, then the lane's height.
func (l splitLayout) vector() (keys []string, values []float64) {
	end := 0.0
	for j, id := range l.ids {
		end += l.targets[j]
		name, dim, fade := 0.0, 1.0, 0.0
		if l.modes[j] == labelFull {
			name = 1
		}
		if l.highlight >= 0 && j != l.highlight {
			dim = .4
		}
		if l.visible[j] && l.modes[j] == labelOutside && l.width > 0 {
			fade = 1
		}
		keys = append(keys, id+"/edge", id+"/name", id+"/dim", id+"/fade")
		values = append(values, end, name, dim, fade)
	}
	return append(keys, "lane"), append(values, float64(l.lane))
}

// edges returns where the segments end, as fractions of the bar, given the
// numbers its motion has moved to.
func (l splitLayout) edges(values []float64) []float64 {
	edges := make([]float64, len(l.ids))
	for j := range edges {
		edges[j] = values[4*j]
		if j > 0 {
			edges[j] = max(edges[j], edges[j-1])
		}
		edges[j] = min(max(edges[j], 0), 1)
	}
	if len(edges) > 0 {
		edges[len(edges)-1] = 1
	}
	return edges
}

// laneHeight returns the lane's height, given the numbers its motion has moved to.
func (l splitLayout) laneHeight(values []float64) float32 { return float32(values[4*len(l.ids)]) }

func splitHeader(opts Options, readout func()) {
	ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Wrap(true), s.Align(s.End), s.Justify(s.SpaceBetween), s.Gap(space(3))).Children(func() {
		ui.Column().Style(s.MinWidth(0), s.Shrink(1), s.Gap(space(.5))).Children(func() {
			if opts.Label != "" {
				ui.Text(opts.Label).Style(s.FontWeight(s.Bold))
			}
			if opts.Description != "" {
				ui.Text(opts.Description).Style(s.FontSize(fontSize(-1)), s.TextColor(s.Palette.TextMuted))
			}
		})
		readout()
	})
}

// splitReadout crossfades between the total and the highlighted slice.
func splitReadout(target *ui.Memo[splitModel], index *ui.Signal[int], highlighted *ui.Memo[bool], total string, formatValue, percent func(float64) string) {
	slice := func() (Slice, float64) {
		m, i := target.Get(), index.Get()
		j := slices.Index(m.indices, i)
		if j < 0 {
			return Slice{Label: total, Value: m.total}, 0
		}
		return m.data[i], m.shares[j]
	}
	ui.Column().Style(s.MinWidth(0), s.Align(s.End), s.Gap(space(.5))).Children(func() {
		ui.Text(func() string { sl, _ := slice(); return sl.Label }).
			Style(s.FontSize(fontSize(-1)), s.TextColor(s.Palette.TextMuted), s.NoWrap(true)).
			ContentTransition(ui.ContentTransition{})
		ui.Row().Style(s.Align(s.End), s.Gap(space(1.5))).Children(func() {
			ui.Text(func() string { sl, _ := slice(); return formatValue(sl.Value) }).
				Style(s.FontSize(fontScale(1.5)), s.FontWeight(s.Bold), s.NoWrap(true), s.FontFeatures("tnum")).
				ContentTransition(ui.ContentTransition{Numeric: true})
			ui.Show(highlighted, func() {
				ui.Text(func() string { _, share := slice(); return percent(share) }).
					Style(s.TextColor(s.Palette.TextMuted), s.NoWrap(true), s.FontFeatures("tnum")).
					ContentTransition(ui.ContentTransition{Numeric: true})
			})
		})
	})
}

// drawSplitBar paints the segments, with the labels that fit inside them.
// values are the numbers the layout's motion has moved to.
func drawSplitBar(p *ui.Painter, bar ui.Rect, l splitLayout, values []float64) {
	if bar.W <= 0 || len(l.ids) == 0 {
		return
	}
	t, edges := p.Theme(), l.edges(values)
	gap := float32(2)
	p.Clip(bar, l.radius, func() {
		start := 0.0
		for j, i := range l.indices {
			x0, x1 := bar.X+float32(start)*bar.W, bar.X+float32(edges[j])*bar.W
			start = edges[j]
			if x1-x0 < .5 {
				continue
			}
			if x0 > bar.X {
				x0 += gap / 2
			}
			if x1 < bar.X+bar.W-.5 {
				x1 -= gap / 2
			}
			seg := ui.Rect{X: x0, Y: bar.Y, W: max(0, x1-x0), H: bar.H}
			shade, name, dim := colorIn(t, i, l.data[i].Color), float32(values[4*j+1]), float32(values[4*j+2])
			p.Fill(seg, shade.Alpha(dim), min(l.radius, 4))
			if l.modes[j] == labelOutside && name <= 0 {
				continue
			}
			fg := contrastText(shade).Alpha(dim)
			p.Clip(seg, 0, func() {
				x, y := seg.X+l.pad, seg.Y+(seg.H-l.lineH)/2
				if name > 0 {
					if col, ok := faded(fg, dim*name); ok {
						p.RichText(x, y, 0, ui.Span{Text: l.names[j], Style: s.Of(s.FontSize(l.size), s.FontWeight(600), s.TextColor(col))})
					}
					x += (l.nameW[j] + l.gapW) * name
				}
				if col, ok := faded(fg, dim*.85); ok {
					p.RichText(x, y, 0, ui.Span{Text: l.shares[j], Style: s.Of(s.FontSize(l.size), s.FontFeatures("tnum"), s.TextColor(col))})
				}
			})
		}
	})
}

// drawSplitLane paints the labels that did not fit in their segments, in the
// lane under the bar of thickness: bar is the lane's box.
func drawSplitLane(p *ui.Painter, lane ui.Rect, thickness float32, l splitLayout, values []float64, rowOf map[string]int) {
	if lane.W <= 0 || len(l.ids) == 0 {
		return
	}
	n := len(l.ids)
	fades, dims, rows := make([]float32, n), make([]float32, n), make([]int, n)
	for j, id := range l.ids {
		dims[j], fades[j], rows[j] = float32(values[4*j+2]), float32(values[4*j+3]), rowOf[id]
	}
	bar := ui.Rect{X: lane.X, Y: lane.Y - thickness, W: lane.W, H: thickness}
	splitOutside(p, p.Theme(), bar, l.edges(values), l.outW, rows, fades, dims, l.names, l.shares, l.size, l.leader, l.spacing, l.lineH+l.rowGap)
}

// splitLegend lists the segments, whose buttons switch each off or back on and
// highlight it while the pointer is over them.
func splitLegend(target *ui.Memo[splitModel], state *State, shakes map[string]func(), percent func(float64) string, off string, toggle func(int)) {
	ids := ui.NewMemoFunc(func() []string {
		m := target.Get()
		ids := make([]string, len(m.indices))
		for j, i := range m.indices {
			ids[j] = m.data[i].ID
		}
		return ids
	}, slices.Equal)
	c := ui.Current()
	type entry struct {
		i       int
		slice   Slice
		visible bool
		share   float64
		ok      bool
	}
	lookup := func(id string) entry {
		m := target.Get()
		for j, i := range m.indices {
			if m.data[i].ID == id {
				return entry{i, m.data[i], m.visible[j], m.shares[j], true}
			}
		}
		return entry{}
	}
	ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Wrap(true), s.Gap(space(1))).Children(func() {
		ui.For(ids, func(id string) string { return id }, func(id string) {
			shake := ui.NewAnimated(0, ui.Animation{Spring: ui.SpringOptions{Duration: 450 * time.Millisecond, Bounce: .7}})
			shakes[id] = func() {
				shake.Jump(c.Theme().Space(1.5))
				shake.Set(0)
			}
			ui.OnCleanup(func() { delete(shakes, id) })
			visible := func() bool { return lookup(id).visible }
			ui.Box().Style(s.MaxWidth(s.Percent(100)), ui.LivePose(ui.AnimatedPose{X: shake})).Children(func() {
				legendButton(func() string {
					e := lookup(id)
					if !e.visible {
						return e.slice.Label + " " + off
					}
					return e.slice.Label + " " + percent(e.share)
				}, visible).Children(func() {
					ui.Box().Style(s.NoShrink(true), s.Width(8), s.Height(8), s.Radius(3), s.Dynamic(func() s.Attr {
						e := lookup(id)
						if !e.visible {
							return s.Of(s.BorderWidth(1), s.BorderColor(s.Palette.TextMuted))
						}
						return s.Background(colorIn(c.Theme(), e.i, e.slice.Color))
					}))
					ui.Text(func() string { return lookup(id).slice.Label }).Style(
						s.FontSize(fontSize(-1)), s.Strikethrough(func() bool { return !visible() }))
					ui.Text(func() string {
						if e := lookup(id); e.visible {
							return percent(e.share)
						}
						return off
					}).Style(s.FontSize(fontSize(-1)), s.TextColor(s.Palette.TextMuted), s.NoWrap(true), s.FontFeatures("tnum")).
						ContentTransition(ui.ContentTransition{Numeric: true})
				}).OnHover(func(in bool) {
					e := lookup(id)
					switch {
					case in && e.visible:
						state.Index.Set(e.i)
					case !in && state.Index.Peek() == e.i:
						state.Index.Set(-1)
					}
				}).OnClick(func() { toggle(lookup(id).i) })
			})
		})
	})
}
