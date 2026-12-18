package main

import (
	"encoding/json"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func TestLayouts(t *testing.T) {
	var roles map[string][]button
	if err := json.Unmarshal(layout, &roles); err != nil || len(roles) != 6 {
		t.Fatal(err)
	}
	dir := t.TempDir()
	for role, buttons := range roles {
		h := 1686
		if role == "guest" {
			h = 843
		}
		f, err := os.Create(filepath.Join(dir, role+".png"))
		if err != nil {
			t.Fatal(err)
		}
		if err := png.Encode(f, image.NewGray(image.Rect(0, 0, 2500, h))); err != nil {
			t.Fatal(err)
		}
		f.Close()
		if role == "guest" {
			if _, err := prepare(dir, role, "123-abc", buttons, nil); err == nil {
				t.Fatal("missing links accepted")
			}
		}
		a, err := prepare(dir, role, "123-abc", buttons, map[string]string{"help": "https://example.org/help", "contact": "https://example.org/contact"})
		if err != nil {
			t.Fatal(role, err)
		}
		var result struct {
			Areas []struct {
				Bounds struct{ X, Y, Width, Height int }
				Action struct{ URI string }
			}
		}
		if err := json.Unmarshal(a.spec, &result); err != nil {
			t.Fatal(err)
		}
		area := 0
		for i, item := range result.Areas {
			b := item.Bounds
			if b.X != area%2500 || b.Y != i/3*843 || b.Height != 843 {
				t.Fatal(role, b)
			}
			area += b.Width
			if role == "admin" && item.Action.URI != "https://liff.line.me/123-abc"+buttons[i].Path {
				t.Fatal(item.Action.URI)
			}
		}
		if area*843 != 2500*h {
			t.Fatal(role, "incomplete coverage")
		}
	}
}
