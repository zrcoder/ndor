package comp

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/egoist/mygo"
)

func TestPrefsPersist(t *testing.T) {
	dir := t.TempDir()
	mygo.App.SetPath(mygo.PathUserData, dir)
	old := pref
	t.Cleanup(func() { pref = old })

	pref = prefs{Sound: false, Theme: "dark", Keys: map[string]string{"run": "Super+R"}}
	savePrefs()
	data, err := os.ReadFile(filepath.Join(dir, prefsName))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "practice") {
		t.Fatalf("practice mode must not persist: %s", data)
	}

	pref = prefs{}
	readPrefs()
	if !reflect.DeepEqual(pref, prefs{Sound: false, Theme: "dark", Keys: map[string]string{"run": "Super+R"}}) {
		t.Fatalf("prefs after reload = %+v", pref)
	}
}
