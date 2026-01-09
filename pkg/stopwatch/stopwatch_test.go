package stopwatch

import (
	"testing"
	"time"
)

func TestStartStopElapsed(t *testing.T) {
	s := New()
	base := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	current := base
	s.SetNow(func() time.Time { return current })

	if s.Elapsed() != 0 {
		t.Fatalf("expected 0, got %v", s.Elapsed())
	}
	s.Start()
	current = current.Add(1500 * time.Millisecond)
	s.Stop()
	if got := s.Elapsed(); got != 1500*time.Millisecond {
		t.Fatalf("elapsed = %v, want 1500ms", got)
	}
}

func TestLap(t *testing.T) {
	s := New()
	base := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	current := base
	s.SetNow(func() time.Time { return current })

	s.Start()
	current = current.Add(1 * time.Second)
	lap1 := s.Lap()
	if lap1 != 1*time.Second {
		t.Fatalf("lap1 = %v, want 1s", lap1)
	}
	current = current.Add(500 * time.Millisecond)
	lap2 := s.Lap()
	if lap2 != 500*time.Millisecond {
		t.Fatalf("lap2 = %v, want 500ms", lap2)
	}
}

func TestReset(t *testing.T) {
	s := New()
	base := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	current := base
	s.SetNow(func() time.Time { return current })

	s.Start()
	current = current.Add(2 * time.Second)
	s.Stop()

	if s.Elapsed() != 2*time.Second {
		t.Fatalf("elapsed before reset = %v, want 2s", s.Elapsed())
	}
	s.Reset()
	if s.Elapsed() != 0 {
		t.Fatalf("elapsed after reset = %v, want 0", s.Elapsed())
	}
}

func TestFormatDuration(t *testing.T) {
	got := FormatDuration(1*time.Minute + 2*time.Second + 3*time.Millisecond)
	if got != "01:02.003" {
		t.Fatalf("format = %q, want 01:02.003", got)
	}
}
