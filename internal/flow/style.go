package flow

import (
	"encoding/hex"
	"strings"
)

// RGBA is a color in the diagram.
type RGBA struct{ R, G, B, A uint8 }

// Look is the resolved appearance of a node.
type Look struct {
	Fill, Stroke, Font RGBA
	StrokeWidth        float32
	Radius             float32
	Bold, Italic       bool
}

// Kind returns the node's shape, in lower case.
func (n *Node) Kind() string {
	shape := strings.ToLower(strings.TrimSpace(n.Shape))
	if shape == "" {
		return "rectangle"
	}
	return shape
}

// Look resolves the node's default style and its style map.
func (n *Node) Look() Look {
	l := Look{
		Fill:        NewColor(255, 255, 255, 255),
		Stroke:      NewColor(100, 108, 124, 255),
		Font:        NewColor(24, 28, 38, 255),
		StrokeWidth: 1.5,
		Radius:      8,
	}
	if s, ok := styleString(n.Style, "fill"); ok {
		l.Fill = ParseColor(s, l.Fill)
	}
	if s, ok := styleString(n.Style, "stroke"); ok {
		l.Stroke = ParseColor(s, l.Stroke)
	}
	if s, ok := styleString(n.Style, "font-color"); ok {
		l.Font = ParseColor(s, l.Font)
	}
	if v, ok := styleFloat(n.Style, "stroke-width"); ok {
		l.StrokeWidth = v
	}
	if v, ok := styleFloat(n.Style, "border-radius"); ok {
		l.Radius = v
	}
	if v, ok := styleBool(n.Style, "bold"); ok {
		l.Bold = v
	}
	if v, ok := styleBool(n.Style, "italic"); ok {
		l.Italic = v
	}
	return l
}

func styleString(m map[string]any, key string) (string, bool) {
	v, ok := m[key]
	if !ok || v == nil {
		return "", false
	}
	s, ok := v.(string)
	return s, ok
}

func styleFloat(m map[string]any, key string) (float32, bool) {
	v, ok := m[key]
	if !ok || v == nil {
		return 0, false
	}
	switch v := v.(type) {
	case int:
		return float32(v), true
	case int64:
		return float32(v), true
	case float64:
		return float32(v), true
	case float32:
		return v, true
	}
	return 0, false
}

func styleBool(m map[string]any, key string) (bool, bool) {
	v, ok := m[key]
	if !ok || v == nil {
		return false, false
	}
	switch v := v.(type) {
	case bool:
		return v, true
	}
	return false, false
}

// NewColor builds a color.
func NewColor(r, g, b, a uint8) RGBA { return RGBA{r, g, b, a} }

// Hex returns the color as #rrggbb.
func (c RGBA) Hex() string {
	var b [3]byte
	b[0], b[1], b[2] = c.R, c.G, c.B
	return "#" + hex.EncodeToString(b[:])
}

var colorNames = map[string]RGBA{
	"black":       NewColor(0, 0, 0, 255),
	"white":       NewColor(255, 255, 255, 255),
	"red":         NewColor(220, 38, 38, 255),
	"green":       NewColor(22, 163, 74, 255),
	"blue":        NewColor(37, 99, 235, 255),
	"yellow":      NewColor(250, 204, 21, 255),
	"orange":      NewColor(249, 115, 22, 255),
	"purple":      NewColor(147, 51, 234, 255),
	"gray":        NewColor(107, 114, 128, 255),
	"grey":        NewColor(107, 114, 128, 255),
	"lightgray":   NewColor(209, 213, 219, 255),
	"lightgrey":   NewColor(209, 213, 219, 255),
	"darkgray":    NewColor(75, 85, 99, 255),
	"darkgrey":    NewColor(75, 85, 99, 255),
	"transparent": NewColor(0, 0, 0, 0),
}

// ParseColor parses a hex color or a common CSS color name, falling back
// to def when it cannot.
func ParseColor(s string, def RGBA) RGBA {
	s = strings.ToLower(strings.TrimSpace(s))
	if c, ok := colorNames[s]; ok {
		return c
	}
	if !strings.HasPrefix(s, "#") {
		return def
	}
	h := s[1:]
	if len(h) == 3 || len(h) == 4 {
		var b strings.Builder
		for _, r := range h {
			b.WriteRune(r)
			b.WriteRune(r)
		}
		h = b.String()
	}
	if len(h) != 6 && len(h) != 8 {
		return def
	}
	raw, err := hex.DecodeString(h)
	if err != nil {
		return def
	}
	c := RGBA{raw[0], raw[1], raw[2], 255}
	if len(raw) == 4 {
		c.A = raw[3]
	}
	return c
}
