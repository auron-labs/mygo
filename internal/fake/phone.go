package fake

import "github.com/auron-labs/mygo/internal/platform"

// Phone is the screen of a phone the backend's windows stand on.
type Phone struct {
	Width, Height, Scale float64
	TextScale            float64
	// Insets are what covers the screen's edges, and Keyboard the same
	// while content has text input: nil where the keyboard is unknown.
	Insets   platform.Insets
	Keyboard *platform.Insets
	Reserved platform.Reserved
}

// SetPhone makes the windows made from then on a phone's: each fills the
// screen, at its scale, and keeps its size. Call it before the app runs.
func (b *Backend) SetPhone(p Phone) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.phone = &p
	b.prefs.TextScale = p.TextScale
	// As a phone's backend says: its pointer is a finger.
	b.prefs.Pointer, b.prefs.AnyPointer = platform.PointerCoarse, platform.PointerCoarse
	b.prefs.NoHover, b.prefs.NoAnyHover = true, true
}

// onPhone returns the phone w fills, or nil.
func (w *Window) onPhone() *Phone {
	if w.Opts != nil && w.Opts.Flyout != nil {
		return nil
	}
	w.b.mu.Lock()
	defer w.b.mu.Unlock()
	return w.b.phone
}

// Insets are the phone's (platform.InsetSurface).
func (s *Surface) Insets() platform.Insets {
	p := s.w.onPhone()
	if p == nil {
		return platform.Insets{}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.textInput.Active && p.Keyboard != nil {
		return *p.Keyboard
	}
	return p.Insets
}

// Reserved is what the phone's system keeps of the screen
// (platform.ReservedSurface).
func (s *Surface) Reserved() platform.Reserved {
	if p := s.w.onPhone(); p != nil {
		return p.Reserved
	}
	return platform.Reserved{}
}
