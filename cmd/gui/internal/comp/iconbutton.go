package comp

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

type IconButtonOption struct {
	Icon       *ui.SVG
	SecondIcon *ui.SVG
	ShowSecond bool
	OnClick    func()
	Primary    bool
}

func IconButton(c *ui.Context, opt IconButtonOption) ui.Element {
	t := c.Theme()
	btn := kit.Press(ui.ButtonBase(c).Margin(t.Space(2.5)).Padding(t.Space(2)).Radius(t.Radius))
	if opt.Primary {
		btn.Background(btn.AnimateColor("bg", t.Accent.Mix(t.AccentHover, unit(btn.Hovered())), ui.Snappy)).TextColor(t.AccentText)
	} else {
		btn.Background(btn.AnimateColor("bg", t.Background.Mix(t.SurfaceHover, unit(btn.Hovered())), ui.Snappy)).Border(1, t.Border)
	}
	if btn.Clicked() {
		sound.Play(sound.Tap)
		opt.OnClick()
	}
	showIcon := opt.Icon
	if opt.SecondIcon != nil && opt.ShowSecond {
		showIcon = opt.SecondIcon
	}
	btn.Children(func() {
		ui.Icon(c, showIcon).Size(16, 16).TextColor(c.Theme().Text)
	})
	return btn
}

func unit(on bool) float32 {
	if on {
		return 1
	}
	return 0
}
