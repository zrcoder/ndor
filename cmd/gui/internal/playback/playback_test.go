package playback

import (
	"testing"
	"time"
)

func TestFrameNeverNegative(t *testing.T) {
	start := time.Now()
	if got := Frame(start.Add(-time.Second), start, 4); got < 0 || got >= 4 {
		t.Fatalf("negative elapsed frame = %d, want [0,4)", got)
	}
	if got := Frame(start, start, 0); got != 0 {
		t.Fatalf("empty sprite sheet frame = %d, want 0", got)
	}
}
