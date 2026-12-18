// Command richmenu prepares role artwork without changing OA assignments.
package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	_ "embed"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/modules/line"
	"github.com/joho/godotenv"
)

//go:embed layout.json
var layout []byte

type button struct{ Label, Path string }
type asset struct {
	role, name, mime string
	spec, data       []byte
}

func prepare(dir, role, liff string, buttons []button, links map[string]string) (asset, error) {
	var a asset
	if !regexp.MustCompile("^[0-9]+-[a-zA-Z0-9_-]+$").MatchString(liff) {
		return a, errors.New("invalid LIFF ID")
	}
	files, err := filepath.Glob(filepath.Join(filepath.Clean(dir), role+".*"))
	if err != nil {
		return a, err
	}
	var file string
	for _, f := range files {
		switch strings.ToLower(filepath.Ext(f)) {
		case ".png", ".jpg", ".jpeg":
			if file != "" {
				return a, errors.New("multiple images for role")
			}
			file = f
		}
	}
	if file == "" {
		return a, errors.New("missing image")
	}
	info, err := os.Stat(file)
	if err != nil {
		return a, err
	}
	if info.Size() > 1000000 {
		return a, errors.New("image exceeds 1 MB")
	}
	data, err := os.ReadFile(file)
	if err != nil {
		return a, err
	}
	h := 1686
	if role == "guest" {
		h = 843
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || cfg.Width != 2500 || cfg.Height != h || len(buttons) != h/843*3 {
		return a, fmt.Errorf("expected 2500 x %d PNG or JPEG with matching layout", h)
	}
	if _, _, err = image.Decode(bytes.NewReader(data)); err != nil {
		return a, err
	}
	edges := []int{0, 833, 1667, 2500}
	var areas []any
	for i, b := range buttons {
		x := i % 3
		uri := links[b.Path]
		if strings.HasPrefix(b.Path, "/") {
			uri = "https://liff.line.me/" + liff + b.Path
		}
		u, err := url.ParseRequestURI(uri)
		if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil {
			return a, fmt.Errorf("missing or invalid HTTPS link for %s", b.Label)
		}
		areas = append(areas, map[string]any{
			"bounds": map[string]int{"x": edges[x], "y": i / 3 * 843, "width": edges[x+1] - edges[x], "height": 843},
			"action": map[string]string{"type": "uri", "label": b.Label, "uri": uri},
		})
	}
	spec := map[string]any{"size": map[string]int{"width": 2500, "height": h}, "selected": true, "chatBarText": "เมนูค่าย", "areas": areas}
	raw, err := json.Marshal(spec)
	if err != nil {
		return a, err
	}
	digest := sha256.Sum256(append(raw, data...))
	name := fmt.Sprintf("CUCM26-%s-%x", role, digest[:10])
	spec["name"] = name
	payload, err := json.Marshal(spec)
	return asset{role, name, "image/" + format, payload, data}, err
}

func run() error {
	dir := flag.String("dir", "rich-menu", "artwork directory")
	roles := flag.String("roles", "admin", "comma-separated roles, or all")
	liff := flag.String("liff", "", "LIFF ID")
	envFile := flag.String("env-file", "", "file containing LINE_CHANNEL_ACCESS_TOKEN")
	help := flag.String("help-url", "", "guest guide HTTPS URL")
	contact := flag.String("contact-url", "", "guest support HTTPS URL")
	upload := flag.Bool("upload", false, "create or reuse menus on the camp OA without assigning them")
	flag.Parse()
	var layouts map[string][]button
	if err := json.Unmarshal(layout, &layouts); err != nil {
		return err
	}
	if *roles == "all" {
		*roles = "guest,participant,staff,mentor,activity,admin"
	}
	var assets []asset
	for _, role := range strings.Split(*roles, ",") {
		buttons, ok := layouts[role]
		if !ok {
			return fmt.Errorf("unknown or repeated role %q", role)
		}
		delete(layouts, role)
		a, err := prepare(*dir, role, *liff, buttons, map[string]string{"help": *help, "contact": *contact})
		if err != nil {
			return fmt.Errorf("%s: %w", role, err)
		}
		assets = append(assets, a)
		fmt.Fprintln(os.Stderr, a.name, len(buttons), "buttons", len(a.data), "bytes")
	}
	if !*upload {
		return nil
	}
	token := os.Getenv("LINE_CHANNEL_ACCESS_TOKEN")
	if *envFile != "" {
		env, err := godotenv.Read(*envFile)
		if err != nil {
			return errors.New("cannot read token file")
		}
		token = env["LINE_CHANNEL_ACCESS_TOKEN"]
	}
	client := line.NewClient("", token)
	for _, a := range assets {
		id, err := client.PublishMenu(context.Background(), "@944zwqfc", a.spec, a.mime, a.data)
		if err != nil {
			return fmt.Errorf("%s: %w", a.role, err)
		}
		fmt.Printf("LINE_RICH_MENU_%s=%s\n", strings.ToUpper(a.role), id)
	}
	return nil
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
