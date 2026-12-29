package sketch

import "testing"

func TestStrokeDataStable(t *testing.T) {
	data := "M0 0 L10 10"
	a := StrokeData(Gen.Path(data, Options(1, 42)))
	b := StrokeData(Gen.Path(data, Options(1, 42)))
	if a != b {
		t.Fatalf("unstable stroke data:\n%s\nvs\n%s", a, b)
	}
	if a == "" {
		t.Fatal("empty stroke data")
	}
}
