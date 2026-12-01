package comp

import (
	"testing"

	"github.com/egoist/mygo"
)

func TestPrefsPersist(t *testing.T) {
	mygo.App.SetPath(mygo.PathUserData, t.TempDir())
	old := pref
	t.Cleanup(func() { pref = old })

	pref = prefs{Sound: false, Theme: "dark", Practice: true}
	savePrefs()

	pref = prefs{}
	readPrefs()
	if pref != (prefs{Sound: false, Theme: "dark", Practice: true}) {
		t.Fatalf("prefs after reload = %+v", pref)
	}
}
