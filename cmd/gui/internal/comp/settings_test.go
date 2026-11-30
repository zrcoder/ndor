package comp

import "testing"

func TestNewSettingsDoesNotWaitForApp(t *testing.T) {
	s := NewSettings()
	if s == nil {
		t.Fatal("NewSettings returned nil")
	}
}
