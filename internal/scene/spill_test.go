package scene

import "testing"

// TestSceneSpillImages checks that a scene hands out a spill image for
// each spilled layer of a drawing, reuses the same images in its next
// drawing, and drops those a drawing did not use when it is Reset.
func TestSceneSpillImages(t *testing.T) {
	s := &Scene{}
	a := s.NextSpillImage()
	b := s.NextSpillImage()
	if a == nil || b == nil || a == b || a.ID() == b.ID() {
		t.Fatalf("NextSpillImage gave %p (%d) then %p (%d), want two images", a, a.ID(), b, b.ID())
	}

	s.Reset(10, 10, Color{})
	if got := s.NextSpillImage(); got != a {
		t.Errorf("after Reset, the first spill image is %p, want %p", got, a)
	}
	if got := s.NextSpillImage(); got != b {
		t.Errorf("after Reset, the second spill image is %p, want %p", got, b)
	}

	// The next drawing uses one image only: trimming drops the other.
	s.Reset(10, 10, Color{})
	if got := s.NextSpillImage(); got != a {
		t.Fatalf("after Reset, the first spill image is %p, want %p", got, a)
	}
	s.TrimSpillImages()
	if len(s.spillImgs) != 1 || s.spillImgs[0] != a {
		t.Fatalf("after a drawing used one image, spillImgs = %v, want only %p", s.spillImgs, a)
	}
	s.Reset(10, 10, Color{})
	if got := s.NextSpillImage(); got != a {
		t.Errorf("after trimming, the first spill image is %p, want %p", got, a)
	}
	if got := s.NextSpillImage(); got == a || got == b {
		t.Errorf("after trimming, the second spill image is %p, want a new image", got)
	}

	// A drawing that spills nothing drops every image at once.
	s.Reset(10, 10, Color{})
	s.TrimSpillImages()
	if len(s.spillImgs) != 0 {
		t.Fatalf("after a drawing spilled nothing, spillImgs = %v, want none", s.spillImgs)
	}
}
