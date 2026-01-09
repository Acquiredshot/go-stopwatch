package stopwatch

import "time"

// Stopwatch provides start/stop/lap functionality with clean design.
type Stopwatch struct {
	now          func() time.Time
	running      bool
	startTime    time.Time
	elapsed      time.Duration
	laps         []time.Duration
	lastLapTotal time.Duration
}

// New returns a new Stopwatch instance.
func New() *Stopwatch {
	return &Stopwatch{now: time.Now}
}

// Start begins timing if not already running.
func (s *Stopwatch) Start() {
	if s.running {
		return
	}
	s.running = true
	s.startTime = s.now()
}

// Stop stops timing and accumulates elapsed duration.
func (s *Stopwatch) Stop() {
	if !s.running {
		return
	}
	s.elapsed += s.now().Sub(s.startTime)
	s.running = false
}

// Reset clears elapsed and laps. If running, restarts from now.
func (s *Stopwatch) Reset() {
	s.elapsed = 0
	s.laps = nil
	s.lastLapTotal = 0
	if s.running {
		s.startTime = s.now()
	}
}

// Elapsed returns the total elapsed duration.
func (s *Stopwatch) Elapsed() time.Duration {
	if s.running {
		return s.elapsed + s.now().Sub(s.startTime)
	}
	return s.elapsed
}

// Lap records a lap duration since the last lap (or start) and returns it.
// If not running, returns 0 and does nothing.
func (s *Stopwatch) Lap() time.Duration {
	if !s.running {
		return 0
	}
	total := s.Elapsed()
	lap := total - s.lastLapTotal
	s.laps = append(s.laps, lap)
	s.lastLapTotal = total
	return lap
}

// Laps returns a copy of recorded laps.
func (s *Stopwatch) Laps() []time.Duration {
	out := make([]time.Duration, len(s.laps))
	copy(out, s.laps)
	return out
}

// Running returns whether the stopwatch is currently running.
func (s *Stopwatch) Running() bool {
	return s.running
}

// SetNow allows injecting a custom time source (useful for tests).
func (s *Stopwatch) SetNow(now func() time.Time) {
	s.now = now
}

// FormatDuration returns a human-friendly mm:ss.mmm string.
func FormatDuration(d time.Duration) string {
	if d < 0 {
		d = -d
	}
	minutes := int(d / time.Minute)
	seconds := int((d % time.Minute) / time.Second)
	millis := int((d % time.Second) / time.Millisecond)
	return sprintf2(minutes, seconds, millis)
}

// sprintf2 avoids importing fmt in the library to keep it minimal.
func sprintf2(m, s, ms int) string {
	// mm:ss.mmm with zero padding
	buf := make([]byte, 0, 9)
	buf = appendTwoDigits(buf, m)
	buf = append(buf, ':')
	buf = appendTwoDigits(buf, s)
	buf = append(buf, '.')
	buf = appendThreeDigits(buf, ms)
	return string(buf)
}

func appendTwoDigits(buf []byte, n int) []byte {
	if n < 10 {
		buf = append(buf, '0', byte('0'+n))
		return buf
	}
	// handle up to 99
	buf = append(buf, byte('0'+(n/10)%10), byte('0'+n%10))
	return buf
}

func appendThreeDigits(buf []byte, n int) []byte {
	// handle up to 999
	buf = append(buf, byte('0'+(n/100)%10), byte('0'+(n/10)%10), byte('0'+n%10))
	return buf
}
