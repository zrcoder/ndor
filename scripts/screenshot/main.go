package main

import (
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/zrcoder/ndor/internal/app"
	"github.com/zrcoder/ndor/internal/app/comp"
	"github.com/zrcoder/ndor/internal/app/sound"
	"github.com/zrcoder/ndor/internal/sketch"
)

func main() {
	dir := "images"
	if err := os.MkdirAll(dir, 0o755); err != nil {
		die(err)
	}

	a := app.New()
	sound.SetEnabled(false)
	// Screenshots use the hand-drawn sketch style.
	sketch.Set(true)
	comp.SketchOn.Set(true)
	tt := ui.NewTester(func() {
		ui.Current().SetTheme(ui.DarkTheme())
		a.View()
	}, 1280, 720)
	tt.Frame()

	shot := func(tab string, wait time.Duration) {
		// Turtle screenshots show the drawing process; the others finish at once.
		comp.ShowProcess.Set(tab == "Turtle")
		if err := tt.Click(tab); err != nil {
			die(fmt.Errorf("click tab %s: %w", tab, err))
		}
		tt.Frame()

		if err := tt.Click("Run"); err != nil {
			if err2 := tt.Click("绘制"); err2 != nil {
				die(fmt.Errorf("%s: click run: %v / %v", tab, err, err2))
			}
		}

		durationPerFrame := 33 * time.Millisecond
		for range int(wait / durationPerFrame) {
			tt.Advance(durationPerFrame)
		}

		path := filepath.Join(dir, strings.ToLower(tab)+".png")
		f, err := os.Create(path)
		if err != nil {
			die(err)
		}
		if err := png.Encode(f, tt.Image()); err != nil {
			_ = f.Close()
			die(err)
		}
		if err := f.Close(); err != nil {
			die(err)
		}
		fmt.Println(path)
	}
	shot("Ndor", 1*time.Second)
	shot("Turtle", 15*time.Second)
	shot("Flow", 0)
	bustReadmeCache("README.md")
	bustReadmeCache("README.zh-CN.md")
}

func bustReadmeCache(path string) {
	b, err := os.ReadFile(path)
	if err != nil {
		die(err)
	}
	s := string(b)
	v := 1
	if m := regexp.MustCompile(`images/(?:ndor|turtle|flow)\.(?:png|jpg)\?v=(\d+)`).FindStringSubmatch(s); len(m) == 2 {
		if n, err := strconv.Atoi(m[1]); err == nil {
			v = n + 1
		}
	}
	vs := strconv.Itoa(v)
	for _, name := range []string{"ndor", "turtle", "flow"} {
		re := regexp.MustCompile(`images/` + name + `\.(?:png|jpg)(\?v=[^)"\s]*)?`)
		s = re.ReplaceAllString(s, "images/"+name+".png?v="+vs)
	}
	if err := os.WriteFile(path, []byte(s), 0o644); err != nil {
		die(err)
	}
	fmt.Println("updated", path, "v="+vs)
}

func die(v any) {
	fmt.Fprintln(os.Stderr, v)
	os.Exit(1)
}
