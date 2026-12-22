package ui

// Leading puts el above row 0, inside the list's scroll content, as a
// title, filter chips or anything else that scrolls with the rows: the
// whole screen can be one list, rather than a List inside a ScrollView,
// keeping its virtualisation, EndReached and NearEnd. It stays shown while
// the list has no rows, unlike Children, which show only then; with
// Children, the empty state lays out below el. A hidden el takes no room.
//
// el spans the list's content width and is laid out there: its own Width
// and Margin are ignored (use padding inside it for insets), and it does
// not scroll sideways with rows wider than the list (RowWidth). Give it an
// element made beside the list, in the same window: a group or run cannot
// be moved into it, and Leading then does nothing.
//
// The list starts at the top of el. Scrolling up past row 0 brings el
// back into view; section headers (Header) stay pinned at the top of the
// list only once el has scrolled out of view. As the items change while
// the list shows its top, it keeps its anchor row in place, which can
// scroll el away: KeepOffset(true) keeps it showing.
//
//	ui.List(messages, Message.Key, messageRow).
//		Leading(ui.Column().Children(func() {
//			ui.Text("Messages").Style(s.FontSize(28), s.FontWeight(s.Bold))
//			ui.Row().Children(func() {
//				ui.Button("All")
//				ui.Button("Unread")
//			})
//		})).
//		Header(func(m Message) bool { return m.IsDay })
func (l *ListElement[T, K]) Leading(el Element) *ListElement[T, K] {
	if !l.Valid() || el.node() == 0 || el.node() == l.id || el.c != l.c {
		return l
	}
	e := l.c.e
	id := el.node()
	if e.within(l.id, id) {
		return l
	}
	n := e.n(id)
	if n.grp&groupBoundary != 0 || n.flags&flagExiting != 0 {
		return l
	}
	switch n.kind {
	case kindRun, kindGroup:
		return l
	}
	old := n.parent
	if old == 0 {
		return l
	}
	if old != l.id {
		if e.within(id, l.id) || e.keepsChildren(old) {
			return l
		}
		if h, ok := e.releaserAt(old); ok && !h.releaseChild(e, id, l.id) {
			return l
		}
		oldText, oldRTL := e.textStyleOf(id), e.rtlAt(id)
		e.unlink(id)
		e.insert(l.id, id, 0)
		e.moved++
		e.restyleMoved(id)
		if e.rtlAt(id) != oldRTL || e.textStyleOf(id) != oldText {
			e.bumpTextStyle()
			e.markTree(id, dirtyText|dirtyLayout|dirtyPaint)
		} else {
			e.markTree(id, dirtyPaint)
		}
		seen := map[nodeID]bool{}
		notify := func(p nodeID) {
			for ; p != 0; p = e.n(p).parent {
				if seen[p] {
					return
				}
				seen[p] = true
				if h, ok := e.movedAt(p); ok {
					h.movedChild(e, id, old, l.id)
				}
			}
		}
		notify(old)
		notify(l.id)
		e.syncLayers()
		e.movedInput(id)
	}
	if old := l.v.leadingNode(); old != 0 && old != id {
		e.remove(old)
	}
	l.v.leading, l.v.leadGen = id, el.gen
	e.mark(l.id, dirtyLayout|dirtyWindow|dirtyPaint|dirtyAccess)
	return l
}
