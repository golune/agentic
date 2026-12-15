package theme

import (
	"image/color"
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

func TestDefaultShowcaseThemeIsMiku(t *testing.T) {
	builtins := Builtins()
	if len(builtins) == 0 || builtins[0].ID != Miku {
		t.Fatalf("first built-in = %+v, want Hatsune Miku", builtins)
	}
	d := Lookup(Miku)
	if d.ID != Miku || d.Character == nil || !strings.Contains(d.Description, "Default showcase") {
		t.Fatalf("miku showcase = %+v", d)
	}
	for _, b := range builtins {
		if b.ID == "ricer" {
			t.Fatal("ricer must not ship as a built-in theme")
		}
	}
	if _, ok := Resolve("ricer"); ok {
		t.Fatal("ricer resolved as a built-in theme")
	}
	if out, err := MarshalDefinition(d); err != nil || !strings.Contains(string(out), `"miku"`) {
		t.Fatalf("miku export: %v %s", err, out)
	}
}

func TestExampleThemeParses(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "docs", "examples", "example-theme.json"))
	if err != nil {
		t.Fatal(err)
	}
	def, err := Parse(data, "docs/examples/example-theme.json")
	if err != nil {
		t.Fatal(err)
	}
	if def.ID != "example-theme" || def.Artwork == nil || def.Artwork.Kind != "frames" || len(def.Artwork.Frames) != 8 {
		t.Fatalf("example = id=%s artwork=%+v", def.ID, def.Artwork)
	}
	if def.Label == "" || len(def.Components) == 0 {
		t.Fatalf("example = %+v", def)
	}
}

func TestFetchArtworkGradientColors(t *testing.T) {
	red := color.RGBA{0xff, 0x20, 0x20, 255}
	blue := color.RGBA{0x20, 0x40, 0xff, 255}
	def, err := Parse([]byte(`{
		"id": "fetch-gradient",
		"palette": {"bg": "#000000", "fg": "#ffffff", "primary": "#00ccff", "accent": "#ff00aa"},
		"artwork": {
			"type": "fetch",
			"logo": ["████████", "████████", "████████", "████████", "████████"],
			"colors": ["#ff2020", "#2040ff"],
			"shading_mode": "blocks"
		}
	}`), "fetch-gradient.json")
	if err != nil {
		t.Fatal(err)
	}
	if len(def.Artwork.Colors) != 2 || hexString(def.Artwork.Colors[0]) != hexString(red) || hexString(def.Artwork.Colors[1]) != hexString(blue) {
		t.Fatalf("gradient colors = %v", def.Artwork.Colors)
	}
	cells := def.Artwork.RenderFetch(0, 40, 16)
	leftRed, rightBlue, blocks := false, false, false
	for y, line := range cells {
		for x, cell := range line {
			if cell.Glyph == "" || cell.Glyph == " " {
				continue
			}
			if strings.ContainsRune("█░▒▓▀▄▌▐▖▗▘▝▚▞▛▜▙▟", []rune(cell.Glyph)[0]) {
				blocks = true
			}
			r, g, b, _ := cell.Color.RGBA()
			if x < 20 && y < 8 && r > b && g < 0x90ff {
				leftRed = true
			}
			if x >= 20 && y >= 8 && b > r {
				rightBlue = true
			}
		}
	}
	if !blocks || !leftRed || !rightBlue {
		t.Fatalf("gradient render blocks=%v leftRed=%v rightBlue=%v", blocks, leftRed, rightBlue)
	}
	if out, err := MarshalDefinition(def); err != nil || !strings.Contains(string(out), `"colors"`) {
		t.Fatalf("fetch gradient export: %v %s", err, out)
	}
}

func TestSystemThemeFetchLogoGradientAndBlocks(t *testing.T) {
	t.Cleanup(ResetTerminalScheme)
	ResetTerminalScheme()
	t.Setenv("AGENTIC_DISTRO", "arch")
	fg := color.RGBA{0xe6, 0xf0, 0xff, 255}
	cursor := color.RGBA{0xff, 0x9a, 0x3c, 255}
	SetTerminalScheme(TerminalScheme{
		Background: color.RGBA{0x0c, 0x12, 0x20, 255},
		Foreground: fg,
		Cursor:     cursor,
	})
	d := SystemDefinition()
	if d.Artwork == nil || d.Artwork.ShadingMode != "blocks" {
		t.Fatalf("system artwork shading mode = %+v", d.Artwork)
	}
	if len(d.Artwork.Colors) < 2 || hexString(d.Artwork.Colors[0]) != hexString(fg) {
		t.Fatalf("system logo gradient should start from terminal foreground: %v", d.Artwork.Colors)
	}
	cells := d.Artwork.RenderFetch(0, 40, 16)
	seen := map[string]bool{}
	blocks := false
	for _, line := range cells {
		for _, cell := range line {
			if cell.Glyph == "" || cell.Glyph == " " {
				continue
			}
			seen[hexString(cell.Color)] = true
			if strings.ContainsRune("█░▒▓▀▄▌▐▖▗▘▝▚▞▛▜▙▟", []rune(cell.Glyph)[0]) {
				blocks = true
			}
		}
	}
	if !blocks || len(seen) < 2 {
		t.Fatalf("system logo blocks=%v colors=%d", blocks, len(seen))
	}
}

func TestFetchArtworkFillsAndScalesWithSlot(t *testing.T) {
	t.Cleanup(ResetTerminalScheme)
	ResetTerminalScheme()
	t.Setenv("AGENTIC_DISTRO", "ubuntu")
	d := SystemDefinition()
	if d.Artwork == nil || d.Artwork.Kind != "fetch" {
		t.Fatal("system fetch artwork missing")
	}
	sizes := [][2]int{{16, 6}, {32, 12}, {64, 24}}
	prevW, prevH := 0, 0
	for _, sz := range sizes {
		w, h := sz[0], sz[1]
		cells := d.Artwork.RenderFetch(0, w, h)
		minX, maxX, minY, maxY := w, -1, h, -1
		for y, line := range cells {
			for x, cell := range line {
				if cell.Glyph == "" || cell.Glyph == " " {
					continue
				}
				if x < minX {
					minX = x
				}
				if x > maxX {
					maxX = x
				}
				if y < minY {
					minY = y
				}
				if y > maxY {
					maxY = y
				}
			}
		}
		inkW, inkH := maxX-minX+1, maxY-minY+1
		if inkW < 1 || inkH < 1 {
			t.Fatalf("slot %dx%d rendered no ink", w, h)
		}
		if inkW > w || inkH > h {
			t.Fatalf("slot %dx%d ink %dx%d overflowed", w, h, inkW, inkH)
		}
		if float64(inkH) < float64(h)*.5 {
			t.Fatalf("slot %dx%d ink height %d did not fill the slot", w, h, inkH)
		}
		if inkW <= prevW || inkH <= prevH {
			t.Fatalf("slot %dx%d ink %dx%d did not grow from %dx%d", w, h, inkW, inkH, prevW, prevH)
		}
		prevW, prevH = inkW, inkH
	}
}

func TestSystemThemeUsesTerminalColorscheme(t *testing.T) {
	t.Cleanup(ResetTerminalScheme)
	ResetTerminalScheme()
	t.Setenv("AGENTIC_DISTRO", "ubuntu")
	brand := SystemDefinition()
	if brand.Artwork == nil || brand.Artwork.Inner == nil {
		t.Fatal("brand fallback missing artwork colors")
	}
	darkBG := color.RGBA{0x10, 0x18, 0x28, 255}
	darkFG := color.RGBA{0xdd, 0xe6, 0xf5, 255}
	cursor := color.RGBA{0xff, 0xb0, 0x60, 255}
	SetTerminalScheme(TerminalScheme{Background: darkBG, Foreground: darkFG, Cursor: cursor})
	dark := SystemDefinition()
	if dark.Palette.BG != darkBG || dark.Palette.FG != darkFG {
		t.Fatalf("system palette did not follow terminal scheme: bg=%v fg=%v", dark.Palette.BG, dark.Palette.FG)
	}
	if dark.Palette.BG == brand.Palette.BG {
		t.Fatal("terminal background did not replace brand background")
	}
	if dark.IsLight() {
		t.Fatal("dark terminal scheme marked light")
	}
	if hexString(dark.Palette.Accent) != hexString(cursor) {
		t.Fatalf("cursor accent = %s, want %s", hexString(dark.Palette.Accent), hexString(cursor))
	}
	lightBG := color.RGBA{0xf7, 0xf3, 0xe8, 255}
	lightFG := color.RGBA{0x20, 0x22, 0x2c, 255}
	SetTerminalScheme(TerminalScheme{Background: lightBG, Foreground: lightFG})
	light := SystemDefinition()
	if !light.IsLight() || light.Palette.BG != lightBG || light.Palette.FG != lightFG {
		t.Fatalf("light terminal scheme not applied: %+v", light.Palette)
	}
	if light.Palette.Primary == nil || light.Palette.Border == nil || light.Palette.Selected == nil {
		t.Fatal("derived light scheme palette incomplete")
	}
	// Updating the polled scheme invalidates the cached definition.
	SetTerminalScheme(TerminalScheme{Background: darkBG, Foreground: darkFG})
	if again := SystemDefinition(); again.Palette.BG != darkBG || hexString(again.Palette.Accent) == hexString(cursor) {
		t.Fatal("system theme cache did not refresh after colorscheme change")
	}
	ResetTerminalScheme()
	if restored := SystemDefinition(); restored.Palette.BG != brand.Palette.BG {
		t.Fatal("reset did not restore distro-brand fallback")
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
