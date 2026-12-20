package main

import "testing"

func TestStackInt(t *testing.T) {
	t.Run("empty stack", func(t *testing.T) {
		var s Stack[int]
		if !s.isEmpty() {
			t.Errorf("isEmpty() = false, want true")
		}
		if s.size() != 0 {
			t.Errorf("size() = %d, want 0", s.size())
		}
		if got, ok := s.pop(); ok || got != 0 {
			t.Errorf("pop() on empty = (%d, %v), want (0, false)", got, ok)
		}
	})

	t.Run("push and pop LIFO", func(t *testing.T) {
		var s Stack[int]
		s.push(1)
		s.push(2)
		s.push(3)

		if s.isEmpty() {
			t.Errorf("isEmpty() = true, want false")
		}
		if s.size() != 3 {
			t.Errorf("size() = %d, want 3", s.size())
		}

		for _, want := range []int{3, 2, 1} {
			got, ok := s.pop()
			if !ok || got != want {
				t.Errorf("pop() = (%d, %v), want (%d, true)", got, ok, want)
			}
		}

		if !s.isEmpty() {
			t.Errorf("isEmpty() = false after popping all, want true")
		}
		if s.size() != 0 {
			t.Errorf("size() = %d after popping all, want 0", s.size())
		}
	})
}

func TestStackString(t *testing.T) {
	var s Stack[string]
	s.push("a")
	s.push("b")

	if got, ok := s.pop(); !ok || got != "b" {
		t.Errorf("pop() = (%q, %v), want (%q, true)", got, ok, "b")
	}
	if got, ok := s.pop(); !ok || got != "a" {
		t.Errorf("pop() = (%q, %v), want (%q, true)", got, ok, "a")
	}
	if got, ok := s.pop(); ok || got != "" {
		t.Errorf("pop() on empty = (%q, %v), want (\"\", false)", got, ok)
	}
	if !s.isEmpty() {
		t.Errorf("isEmpty() = false, want true")
	}
}
