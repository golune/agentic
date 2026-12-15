package theme

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseCustomTheme(t *testing.T) {
	data := `{
		"id": "neon-lab",
		"label": "Neon Lab",
		"description": "Test theme",
		"palette": {
			"bg": "#010203", "fg": "#fafafa", "primary": "#11eeff",
			"accent": "#ff44cc", "success": "#33dd88", "warning": "#ffbb33"
		},
		"components": {
			"header": {"fg": "accent", "bold": true, "underline": true},
			"footer": {"fg": "#123456", "bg": "surface"}
		},
		"effects": {"scanlines": true, "particle_glyphs": "+*", "trail_length": 7, "glow_speed": 5},
		"artwork": {
			"type": "frames",
			"frames": ["ONE\nTWO", "THREE\nFOUR"],
			"fps": 4,
			"colors": ["primary", "accent"]
		}
	}`
	def, err := Parse([]byte(data), "neon-lab.json")
	if err != nil {
		t.Fatal(err)
	}
	if def.ID != "neon-lab" || def.Label != "Neon Lab" || !def.Custom || def.Source != "neon-lab.json" {
		t.Fatalf("metadata = %+v", def)
	}
	if !def.Components[ComponentHeader].Set || !def.Components[ComponentHeader].Bold || !def.Components[ComponentHeader].Underline {
		t.Fatalf("header component = %+v", def.Components[ComponentHeader])
	}
	if def.Components[ComponentHeader].Fg == nil || def.Components[ComponentFooter].Bg == nil {
		t.Fatal("component colors not resolved")
	}
	if !def.Effects.Scanlines || def.Effects.ParticleGlyphs != "+*" || def.Effects.TrailLength != 7 || def.Effects.GlowSpeed != 5 {
		t.Fatalf("effects = %+v", def.Effects)
	}
	if !def.Effects.Particles || !def.Effects.Waveform || !def.Effects.Glow || !def.Effects.Trails {
		t.Fatalf("default effects disabled: %+v", def.Effects)
	}
	if def.Artwork == nil || def.Artwork.Kind != "frames" || len(def.Artwork.Frames) != 2 || def.Artwork.FPS != 4 || len(def.Artwork.Colors) != 2 || !def.Artwork.ColorCycle {
		t.Fatalf("artwork = %+v", def.Artwork)
	}
	if def.Palette.Surface == nil || def.Palette.Border == nil || def.Palette.Error == nil || def.Palette.Info == nil {
		t.Fatal("derived palette roles missing")
	}
}

func TestParseFetchArtwork(t *testing.T) {
	data := `{
		"id": "fetch-test",
		"palette": {"bg": "#000000", "fg": "#ffffff", "primary": "#00ccff", "accent": "#ff00aa"},
		"artwork": {
			"type": "fetch",
			"logo": [" /\\ ", "/  \\", " \\/ "],
			"shading_mode": "blocks",
			"spin": "xyz",
			"speed": 2,
			"size": 1,
			"depth": 2
		}
	}`
	def, err := Parse([]byte(data), "fetch.json")
	if err != nil {
		t.Fatal(err)
	}
	if def.Artwork == nil || def.Artwork.Kind != "fetch" || def.Artwork.ShadingMode != "blocks" {
		t.Fatalf("artwork = %+v", def.Artwork)
	}
	first := def.Artwork.RenderFetch(0, 40, 16)
	if !hasFetchInk(first) {
		t.Fatal("fetch artwork rendered no cells")
	}
	second := def.Artwork.RenderFetch(.4, 40, 16)
	if !hasFetchInk(second) {
		t.Fatal("fetch artwork rendered no cells later")
	}
	if fetchEqual(first, second) {
		t.Fatal("fetch artwork did not animate")
	}
}

func hasFetchInk(rows [][]FetchCell) bool {
	for _, row := range rows {
		for _, cell := range row {
			if cell.Glyph != "" && cell.Glyph != " " {
				return true
			}
		}
	}
	return false
}

func fetchEqual(a, b [][]FetchCell) bool {
	if len(a) != len(b) {
		return false
	}
	for y := range a {
		if len(a[y]) != len(b[y]) {
			return false
		}
		for x := range a[y] {
			if a[y][x].Glyph != b[y][x].Glyph {
				return false
			}
		}
	}
	return true
}

func TestParseRejectsInvalidThemes(t *testing.T) {
	cases := []string{
		`{`,
		`{"label":"No ID"}`,
		`{"id":"Dark"}`,
		`{"id":"dark"}`,
		`{"id":"system"}`,
		`{"id":"x","palette":{"bg":"not-a-color"}}`,
		`{"id":"x","palette":{"unknown":"#fff"}}`,
		`{"id":"x","components":{"no-such-component":{"fg":"primary"}}}`,
		`{"id":"x","components":{"header":{"fg":"missing"}}}`,
		`{"id":"x","artwork":{"type":"frames","frames":[]}}`,
		`{"id":"x","artwork":{"type":"frames","frames":["ok"],"fps":99}}`,
		`{"id":"x","artwork":{"type":"frames","frames":["bad\x1b[31m"]}}`,
		`{"id":"x","artwork":{"type":"fetch","logo":[]}}`,
		`{"id":"x","artwork":{"type":"fetch","logo":["x"],"spin":"q"}}`,
		`{"id":"x","artwork":{"type":"unknown"}}`,
	}
	for _, body := range cases {
		if _, err := Parse([]byte(body), "bad.json"); err == nil {
			t.Fatalf("accepted invalid theme: %s", body)
		}
	}
}

func TestThemeDiscoveryAndReload(t *testing.T) {
	t.Cleanup(ResetCustom)
	dir := t.TempDir()
	write := func(name, body string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write("good.json", `{"id":"good","label":"Good","palette":{"bg":"#101010","fg":"#eeeeee","primary":"#00ffff"}}`)
	write("broken.json", `{"id":"broken","palette":{"bg":"nope"}}`)
	write("builtin.json", `{"id":"dark"}`)
	ids, err := Reload(dir)
	if err == nil || len(ids) != 1 || ids[0] != "good" {
		t.Fatalf("loaded %v err=%v", ids, err)
	}
	if d, ok := Resolve("good"); !ok || d.Label != "Good" {
		t.Fatalf("custom theme not resolved: %+v %v", d, ok)
	}
	if _, ok := Resolve("broken"); ok {
		t.Fatal("invalid theme loaded")
	}
	if Lookup("does-not-exist").ID != Dark {
		t.Fatal("missing theme did not fall back to Dark")
	}
	if err := os.Remove(filepath.Join(dir, "broken.json")); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(dir, "builtin.json")); err != nil {
		t.Fatal(err)
	}
	write("good.json", `{"id":"good","label":"Renamed","palette":{"bg":"#202020","fg":"#ffffff","primary":"#ff00ff"},"artwork":{"type":"frames","frames":["x","y"]}}`)
	if ids, err = Reload(dir); err != nil || len(ids) != 1 {
		t.Fatalf("reload: %v %v", ids, err)
	}
	if d, _ := Resolve("good"); d.Label != "Renamed" || d.Artwork == nil {
		t.Fatalf("reload did not replace definition: %+v", d)
	}
	ResetCustom()
	if _, ok := Resolve("good"); ok {
		t.Fatal("custom theme remained after reset")
	}
}

func TestRicerShowcaseTheme(t *testing.T) {
	d := Lookup(Ricer)
	if d.ID != Ricer || d.Artwork == nil || d.Artwork.Kind != "frames" || len(d.Artwork.Frames) < 2 {
		t.Fatalf("ricer artwork = %+v", d.Artwork)
	}
	if !d.Components[ComponentSelected].Set || !d.Effects.Scanlines || d.Effects.TrailLength == 0 {
		t.Fatal("ricer showcase is missing component/effect features")
	}
	if d.Artwork.Frames[0] == d.Artwork.Frames[1] {
		t.Fatal("ricer frames do not animate")
	}
	if out, err := MarshalDefinition(d); err != nil || !strings.Contains(string(out), `"ricer"`) || !strings.Contains(string(out), `"frames"`) {
		t.Fatalf("ricer export: %v %s", err, out)
	}
}

func TestExampleThemeParses(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "docs", "examples", "ricer.json"))
	if err != nil {
		t.Fatal(err)
	}
	def, err := Parse(data, "docs/examples/ricer.json")
	if err != nil {
		t.Fatal(err)
	}
	if def.ID != "my-ricer" || def.Artwork == nil || def.Artwork.Kind != "frames" || len(def.Artwork.Frames) != 8 {
		t.Fatalf("example = id=%s artwork=%+v", def.ID, def.Artwork)
	}
}

func TestSystemThemeDetectionAndFallback(t *testing.T) {
	t.Setenv("AGENTIC_DISTRO", "ubuntu")
	ubuntu := SystemDefinition()
	if ubuntu.ID != System || !strings.Contains(ubuntu.Label, "Ubuntu") || ubuntu.Artwork == nil || ubuntu.Artwork.Kind != "fetch" {
		t.Fatalf("ubuntu system theme = %+v", ubuntu)
	}
	if !hasFetchInk(ubuntu.Artwork.RenderFetch(0, 36, 14)) {
		t.Fatal("ubuntu fetch icon is empty")
	}
	if _, ok := ubuntu.Palette.Resolve("primary"); !ok {
		t.Fatal("system palette missing primary")
	}

	t.Setenv("AGENTIC_DISTRO", "arch")
	arch := SystemDefinition()
	if !strings.Contains(arch.Label, "Arch") {
		t.Fatalf("arch label = %q", arch.Label)
	}
	if arch.Palette.Primary == ubuntu.Palette.Primary {
		t.Fatal("distribution palettes did not change")
	}

	t.Setenv("AGENTIC_DISTRO", "mystery-os")
	unknown := DetectDistro()
	if unknown.ID != "mystery-os" || unknown.Name == "" || len(unknown.Logo) == 0 {
		t.Fatalf("unknown fallback = %+v", unknown)
	}
	if p := PaletteForDistro(unknown); p.BG == nil || p.FG == nil || p.Primary == nil {
		t.Fatal("fallback palette incomplete")
	}

	t.Setenv("AGENTIC_DISTRO", "")
	t.Setenv("AGENTIC_OS_RELEASE", filepath.Join(t.TempDir(), "missing-os-release"))
	missing := DetectDistro()
	if missing.Name != "Linux" || len(missing.Logo) == 0 {
		t.Fatalf("missing os-release fallback = %+v", missing)
	}
}
