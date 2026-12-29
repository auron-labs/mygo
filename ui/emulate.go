package ui

// EmulateTouch makes the windows made from then on follow fingers and lay out
// inside their surfaces' insets, as a phone's do, so that a desktop can stand
// in for one in tests (package apptest/flow). Call it before any window is
// made. A Tester follows fingers once given SetInsets or a finger.
func EmulateTouch() { newTouch = newFingers }
