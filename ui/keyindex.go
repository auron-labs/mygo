package ui

import "reflect"

// siblingKeyed reports whether a node other than id under id's parent,
// through groups, has the key k: a node that is not removed or leaving,
// nor one a Dynamic making its elements anew replaces.
//
// Element.Key asks it of each node it keys, so the keyed nodes under a
// parent are found through an index rather than a walk of the siblings,
// which would make n keyed rows cost n² to build. The index holds every
// keyed node its parent's walk could reach, and a node found in it counts
// only once checked to be reached now, as the walk would reach it.
func (e *engine) siblingKeyed(id nodeID, k any) bool {
	p := e.keyParent(id)
	if p == 0 || k == nil || !reflect.TypeOf(k).Comparable() {
		// Keys Go cannot compare equal none (sameKey).
		return false
	}
	ix, _ := e.keyed.(*keyIndex)
	if ix == nil {
		ix = &keyIndex{built: map[nodeID]bool{}, nodes: map[parentKey][]nodeID{}}
		e.keyed = ix
	}
	if !ix.built[p] {
		ix.built[p] = true
		for c := e.n(p).first; c != 0; c = e.n(c).next {
			ix.collect(e, p, c)
		}
	}
	for _, c := range ix.nodes[parentKey{p, k}] {
		if sameKey(e.nodeKey(c), k) && e.keyReached(c, p, id) {
			return true
		}
	}
	return false
}

// passKeys reports whether siblingKeyed looks through id to what it holds:
// a group that is no element of its own, unkeyed.
func (e *engine) passKeys(id nodeID) bool {
	return e.n(id).kind == kindGroup && e.ext[id] == nil && e.nodeKey(id) == nil
}

// keyParent returns the parent whose keys id's must differ from: its
// parent, through the groups siblingKeyed looks through.
func (e *engine) keyParent(id nodeID) nodeID {
	p := e.n(id).parent
	for p != 0 && e.passKeys(p) {
		p = e.n(p).parent
	}
	return p
}

// keyReached reports whether siblingKeyed's walk of p's children for id
// reaches c: through the groups it looks through, none of them id,
// removed, leaving, or replaced by a Dynamic making its elements anew.
func (e *engine) keyReached(c, p, id nodeID) bool {
	for {
		if c == id {
			return false
		}
		n := e.n(c)
		if n.flags&(flagRemoved|flagExiting) != 0 {
			return false
		}
		if e.replacing != 0 && n.parent == e.replacing && c != e.building {
			return false // what a Dynamic making its elements anew replaces
		}
		q := n.parent
		if q == p {
			return true
		}
		if q == 0 || !e.passKeys(q) {
			return false
		}
		c = q
	}
}

// keyAdder is what the engine calls of the key index (keyIndex) as nodes
// are keyed and linked.
type keyAdder interface{ add(e *engine, id nodeID) }

// keyIndex is the keyed nodes under the parents siblingKeyed was asked
// of, by parent and key. It may hold nodes that left or changed their key
// since, which siblingKeyed passes over, and is let go of as nodes are
// freed (recycle).
type keyIndex struct {
	// built are the parents whose keyed nodes the index holds.
	built map[nodeID]bool
	nodes map[parentKey][]nodeID
}

type parentKey struct {
	p nodeID
	k any
}

// collect adds c, under p, and what siblingKeyed's walk reaches inside it.
// Nodes removed or leaving are added too: one leaving may come back.
func (ix *keyIndex) collect(e *engine, p, c nodeID) {
	if k := e.nodeKey(c); k != nil {
		if reflect.TypeOf(k).Comparable() {
			pk := parentKey{p, k}
			ix.nodes[pk] = append(ix.nodes[pk], c)
		}
		return
	}
	if e.passKeys(c) {
		for d := e.n(c).first; d != 0; d = e.n(d).next {
			ix.collect(e, p, d)
		}
	}
}

// add adds id, given a key or linked under another parent, and what it
// holds.
func (ix *keyIndex) add(e *engine, id nodeID) {
	if p := e.keyParent(id); p != 0 && ix.built[p] {
		ix.collect(e, p, id)
	}
}
