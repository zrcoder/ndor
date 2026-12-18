package turtle

import (
	"testing"
	"time"
)

func TestPlaybackFrameNeverNegative(t *testing.T) {
	start := time.Now()
	if got := playbackFrame(start.Add(-time.Second), start, 4); got < 0 || got >= 4 {
		t.Fatalf("negative elapsed frame = %d, want [0,4)", got)
	}
	if got := playbackFrame(start, start, 0); got != 0 {
		t.Fatalf("empty sprite sheet frame = %d, want 0", got)
	}
}
