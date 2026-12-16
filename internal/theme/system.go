package theme

import (
	"bufio"
	"image/color"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// Distro describes the detected distribution and its visual identity.
type Distro struct {
	ID        string
	Name      string
	Primary   string
	Secondary string
	Logo      []string
}

var genericLogo = []string{
	`       .-"""""-.       `,
	`     .'  .-"""-.  '.    `,
	`    /   /  ___  \   \   `,
	`   |   |  /   \  |   |  `,
	`   |   | | o o | |   |  `,
	`   |   | |  ^  | |   |  `,
	`    \   \ \___/ /   /   `,
	`     '.  '-...-'  .'    `,
	`       '-._____.-'      `,
	`     __/         \__    `,
	`    /   /|     |\   \   `,
	`   /___/ |_____| \___\  `,
}

var distroCatalog = map[string]Distro{
	"ubuntu": {ID: "ubuntu", Name: "Ubuntu", Primary: "#E95420", Secondary: "#77216F", Logo: []string{
		"               MMMMM ",
		"        MMMMM  MMMMM ",
		"     MMMM   MMM      ",
		"   MMM         MMM   ",
		"     M           MM  ",
		" MMM   M         MM  ",
		" MMM   M         MM  ",
		"     M           MM  ",
		"   MMM         MMM   ",
		"     MMMM   MMM      ",
		"        MMMMM  MMMMM ",
		"               MMMMM ",
	}},
	"debian": {ID: "debian", Name: "Debian", Primary: "#D70A53", Secondary: "#A80030", Logo: []string{
		`        .-"""""-.       `,
		`      .'  _   _  '.     `,
		`     /   / \ / \   \    `,
		`    |   |   o   |   |   `,
		`    |   |  / \  |   |   `,
		`     \   \ \_/ /   /    `,
		`      '.  '---'  .'     `,
		`        '-.___.-'       `,
		`   .--.   .-""-.   .--. `,
		`  /    \ /      \ /    \`,
		`  \    / \      / \    /`,
		`   '--'   '-....-'  '--' `,
	}},
	"fedora": {ID: "fedora", Name: "Fedora", Primary: "#51A2DA", Secondary: "#294172", Logo: []string{
		`         .-""""-.      `,
		`       .'        '.    `,
		`      /   .--.     \   `,
		`     |   /    \     |  `,
		`     |  |  ()  |    |  `,
		`     |   \    /     |  `,
		`      \   '--'     /   `,
		`       '.        .'    `,
		`         '-....-'      `,
		`     .-'        '-.    `,
		`    /              \   `,
		`    '-............-'   `,
	}},
	"arch": {ID: "arch", Name: "Arch Linux", Primary: "#1793D1", Secondary: "#0F6FA3", Logo: []string{
		`           /\           `,
		`          /  \          `,
		`         / /\ \         `,
		`        / /  \ \        `,
		`       / / /\ \ \       `,
		`      / / /  \ \ \      `,
		`     / / / /\ \ \ \     `,
		`    / / / /  \ \ \ \    `,
		`   / / / / /\ \ \ \ \   `,
		`  / / / / /  \ \ \ \ \  `,
		` /_/_/_/_/    \_\_\_\_\ `,
		`                        `,
	}},
	"gentoo": {ID: "gentoo", Name: "Gentoo", Primary: "#54487A", Secondary: "#DDDAEC", Logo: []string{
		"         -/oyddmdhs+:.          ",
		"     -odNMMMMMMMMNNmhy+-        ",
		"   -yNMMMMMMMMMMMNNNmmdhy+-     ",
		" omMMMMMMMMMMMMNmdmmmmddhhy/    ",
		" omMMMMMMMMMMMNhhyyyohmdddhhhdo ",
		".ydMMMMMMMMMMdhs++so/smdddhhhhdm",
		" oyhdmNMMMMMMMNdyooydMddddhhhhyhN",
		"  :oyhhdNNMMMMMMMNNMMMdddhhhhhyym",
		"    .:+sydNMMMMMNNMMMMdddhhhhhhmM",
		"       /mMMMMMMNNNMMMdddhhhhhmMNh",
		"    oNMMMMMMMNNNMMMddddhhdmMNhs+ ",
		"  sNMMMMMMMMNNNMMMdddddmNMmhs/.  ",
		" /NMMMMMMMMNNNNMMMdddmNMNdso:    ",
		"+MMMMMMMNNNNNMMMMdMNMNdso/-      ",
		"yMMNNNNNNNMMMMMNNMmhs+/-         ",
		"/hMMNNNNNNNNMNdhs++/-            ",
		"/ohdmmddhys+++/:.                ",
		"  -//////:--.                   ",
	}},
	"nixos": {ID: "nixos", Name: "NixOS", Primary: "#5277C3", Secondary: "#7EBDC2", Logo: []string{
		`    \     /     \     /    `,
		`   / \   / \   / \   / \   `,
		`  /   \ /   \ /   \ /   \  `,
		` /_____/_____/_____/_____\ `,
		` \     \     /     \     / `,
		`  \     \   / \   /     /  `,
		`   \     \ /   \ /     /   `,
		`    \_____/     \_____/    `,
		`    /     \_____/     \    `,
		`   /     / \   / \     \   `,
		`  /_____/   \ /   \_____\  `,
		` \     \    / \    /     / `,
	}},
	"opensuse": {ID: "opensuse", Name: "openSUSE", Primary: "#73BA25", Secondary: "#35B9AB", Logo: []string{
		`          .-""""-.      `,
		`        .'        '.    `,
		`       /    .--.    \   `,
		`      |    /    \    |  `,
		`      |   |  oo  |   |  `,
		`      |    \    /    |  `,
		`       \    '--'    /   `,
		`        '.        .'    `,
		`          '-....-'      `,
		`      .--.        .--.  `,
		`     /    \      /    \ `,
		`     '----'      '----' `,
	}},
	"alpine": {ID: "alpine", Name: "Alpine Linux", Primary: "#0D597F", Secondary: "#3B8EB5", Logo: []string{
		`           /\           `,
		`          /  \          `,
		`         / /\ \         `,
		`        / /  \ \        `,
		`       / / /\ \ \       `,
		`      / / /  \ \ \      `,
		`     / / /    \ \ \     `,
		`    / / /      \ \ \    `,
		`   / / /   /\   \ \ \   `,
		`  / / /   /  \   \ \ \  `,
		` /_/_/___/____\___\_\_\ `,
		`                        `,
	}},
	"void": {ID: "void", Name: "Void Linux", Primary: "#478061", Secondary: "#8BC34A", Logo: []string{
		`        .-""""""-.      `,
		`      .'          '.    `,
		`     /   .------.   \   `,
		`    |   /        \   |  `,
		`    |  |   void   |  |  `,
		`    |   \        /   |  `,
		`     \   '------'   /   `,
		`      '.          .'    `,
		`        '-......-'      `,
		`       /          \     `,
		`      /            \    `,
		`     '--------------'   `,
	}},
	"manjaro": {ID: "manjaro", Name: "Manjaro", Primary: "#35BF5C", Secondary: "#2C7A47", Logo: []string{
		`    .-.   .-.   .-.    `,
		`   /   \ /   \ /   \   `,
		`  |     |     |     |  `,
		`  |  .--'     '--.  |  `,
		`  |  |           |  |  `,
		`  |  '--.     .--'  |  `,
		`  |     |     |     |  `,
		`   \   / \   / \   /   `,
		`    '-'   '-'   '-'    `,
		`       .---------.     `,
		`      /           \    `,
		`      '-----------'    `,
	}},
	"mint": {ID: "mint", Name: "Linux Mint", Primary: "#87CF3E", Secondary: "#3D9A50", Logo: []string{
		`      .-""""""-.      `,
		`    .'  .-""-.  '.    `,
		`   /  .'      '.  \   `,
		`  |  /   .--.   \  |  `,
		`  | |   /    \   | |  `,
		`  | |  |  ()  |  | |  `,
		`  | |   \    /   | |  `,
		`  |  \   '--'   /  |  `,
		`   \  '.      .'  /   `,
		`    '.  '----'  .'    `,
		`      '-......-'      `,
	}},
	"pop": {ID: "pop", Name: "Pop!_OS", Primary: "#48B9C7", Secondary: "#F4A261", Logo: []string{
		`        .-""""-.      `,
		`      .'        '.    `,
		`     /   .--.     \   `,
		`    |   /    \     |  `,
		`    |  |  ||  |    |  `,
		`    |   \    /     |  `,
		`     \   '--'     /   `,
		`      '.        .'    `,
		`        '-....-'      `,
		`     .---.    .---.   `,
		`    /     \  /     \  `,
		`    '-----'  '-----'  `,
	}},
	"elementary": {ID: "elementary", Name: "elementary OS", Primary: "#64BAFF", Secondary: "#3689E6", Logo: []string{
		`        .-""""-.      `,
		`      .'        '.    `,
		`     /   .--.     \   `,
		`    |   /  o \     |  `,
		`    |   |    |     |  `,
		`    |   \  o /     |  `,
		`     \   '--'     /   `,
		`      '.        .'    `,
		`        '-....-'      `,
		`      .----------.    `,
		`      '----------'    `,
	}},
	"kali": {ID: "kali", Name: "Kali Linux", Primary: "#268BEE", Secondary: "#1B5FA8", Logo: []string{
		`        .-""""-.      `,
		`      .'        '.    `,
		`     /   .--.     \   `,
		`    |   / /\ \     |  `,
		`    |  | |  | |    |  `,
		`    |   \ \/ /     |  `,
		`     \   '--'     /   `,
		`      '.        .'    `,
		`        '-....-'      `,
		`    .-'          '-.  `,
		`   /   .--------.   \ `,
		`   '---'        '---' `,
	}},
	"centos": {ID: "centos", Name: "CentOS", Primary: "#9C1B31", Secondary: "#FFD400", Logo: []string{
		`      .-""""""-.      `,
		`    .'          '.    `,
		`   /    .----.    \   `,
		`  |   .'      '.   |  `,
		`  |  |   .--.   |  |  `,
		`  |  |  |    |  |  |  `,
		`  |  |   '--'   |  |  `,
		`  |   '.      .'   |  `,
		`   \    '----'    /   `,
		`    '.          .'    `,
		`      '-......-'      `,
	}},
	"rocky": {ID: "rocky", Name: "Rocky Linux", Primary: "#10B981", Secondary: "#047857", Logo: []string{
		`          /^\          `,
		`         /   \         `,
		`        / /^\ \        `,
		`       / /   \ \       `,
		`      / / /^\ \ \      `,
		`     / / /   \ \ \     `,
		`    / / / /^\ \ \ \    `,
		`   / / / /   \ \ \ \   `,
		`  /_/_/_/     \_\_\_\  `,
		`      .-------.        `,
		`      '-------'        `,
	}},
	"almalinux": {ID: "almalinux", Name: "AlmaLinux", Primary: "#FF4649", Secondary: "#C53030", Logo: []string{
		`        .-""""-.      `,
		`      .'        '.    `,
		`     /   .--.     \   `,
		`    |   /    \     |  `,
		`    |  |  /\  |    |  `,
		`    |   \    /     |  `,
		`     \   '--'     /   `,
		`      '.        .'    `,
		`        '-....-'      `,
		`     .---.  .---.     `,
		`    /     \/     \    `,
		`    '-------------'    `,
	}},
	"solus": {ID: "solus", Name: "Solus", Primary: "#5294E2", Secondary: "#3B6EA5", Logo: []string{
		`          .--.         `,
		`        .'    '.       `,
		`       /  .--.  \      `,
		`      |  /    \  |     `,
		`      | |  ()  | |     `,
		`      |  \    /  |     `,
		`       \  '--'  /      `,
		`        '.    .'       `,
		`          '--'         `,
		`      .----------.     `,
		`     /            \    `,
		`     '------------'    `,
	}},
	"endeavouros": {ID: "endeavouros", Name: "EndeavourOS", Primary: "#7F7FFF", Secondary: "#5E5ED9", Logo: []string{
		`        .-""""-.      `,
		`      .'        '.    `,
		`     /   .--.     \   `,
		`    |   / /\ \     |  `,
		`    |  | /  \ |    |  `,
		`    |  | \  / |    |  `,
		`    |   \ \/ /     |  `,
		`     \   '--'     /   `,
		`      '.        .'    `,
		`        '-....-'      `,
		`      .---------.     `,
		`      '---------'     `,
	}},
	"chimera": {ID: "chimera", Name: "Chimera Linux", Primary: "#00A6A6", Secondary: "#B45CFF", Logo: []string{
		`      .-""""""-.      `,
		`    .'  .-..-.  '.    `,
		`   /   /  __  \   \   `,
		`  |   |  /  \  |   |  `,
		`  |   | | oo | |   |  `,
		`  |   |  \__/  |   |  `,
		`   \   \      /   /   `,
		`    '.  '----'  .'    `,
		`      '-......-'      `,
		`   .--.   /\   .--.   `,
		`  /    \ /  \ /    \  `,
		`  '----' '--' '----'  `,
	}},
	"gentoo-prefix":       {ID: "gentoo", Name: "Gentoo", Primary: "#54487A", Secondary: "#DDDAEC"},
	"linuxmint":           {ID: "mint", Name: "Linux Mint", Primary: "#87CF3E", Secondary: "#3D9A50"},
	"pop_os":              {ID: "pop", Name: "Pop!_OS", Primary: "#48B9C7", Secondary: "#F4A261"},
	"opensuse-tumbleweed": {ID: "opensuse", Name: "openSUSE Tumbleweed", Primary: "#73BA25", Secondary: "#35B9AB"},
	"opensuse-leap":       {ID: "opensuse", Name: "openSUSE Leap", Primary: "#73BA25", Secondary: "#35B9AB"},
	"rhel":                {ID: "centos", Name: "Red Hat Enterprise Linux", Primary: "#EE0000", Secondary: "#CC0000"},
	"fedora-ostree":       {ID: "fedora", Name: "Fedora", Primary: "#51A2DA", Secondary: "#294172"},
	"alpine-linux":        {ID: "alpine", Name: "Alpine Linux", Primary: "#0D597F", Secondary: "#3B8EB5"},
	"nixos-unstable":      {ID: "nixos", Name: "NixOS", Primary: "#5277C3", Secondary: "#7EBDC2"},
}

func normalizeDistroKey(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = strings.Trim(s, `"'`)
	s = strings.ReplaceAll(s, " ", "-")
	return s
}

func lookDistro(keys ...string) (Distro, bool) {
	for _, key := range keys {
		key = normalizeDistroKey(key)
		if key == "" {
			continue
		}
		if d, ok := distroCatalog[key]; ok {
			return finishDistro(d), true
		}
		for name, d := range distroCatalog {
			if strings.HasPrefix(key, name+"-") || strings.HasPrefix(key, name) && len(key) <= len(name)+4 {
				return finishDistro(d), true
			}
		}
	}
	return Distro{}, false
}

func finishDistro(d Distro) Distro {
	if len(d.Logo) == 0 {
		d.Logo = genericLogo
	}
	return d
}

func parseOSRelease(path string) map[string]string {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer func() { _ = f.Close() }()
	out := map[string]string{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		value = strings.TrimSpace(value)
		if len(value) >= 2 && (value[0] == '"' || value[0] == '\'') && value[len(value)-1] == value[0] {
			value = value[1 : len(value)-1]
		}
		value = strings.ReplaceAll(value, `\"`, `"`)
		value = strings.ReplaceAll(value, `\\`, `\`)
		out[strings.TrimSpace(key)] = value
	}
	return out
}

// DetectDistro inspects /etc/os-release (or AGENTIC_OS_RELEASE) and resolves
// its visual identity. Unknown or unavailable distributions return a neutral
// Linux identity with the generic fallback logo.
func DetectDistro() Distro {
	id, name, like := "", "", ""
	if forced := normalizeDistroKey(os.Getenv("AGENTIC_DISTRO")); forced != "" {
		id = forced
	} else {
		paths := []string{"/etc/os-release", "/usr/lib/os-release"}
		if override := strings.TrimSpace(os.Getenv("AGENTIC_OS_RELEASE")); override != "" {
			paths = []string{override}
		}
		for _, path := range paths {
			info := parseOSRelease(path)
			if len(info) == 0 {
				continue
			}
			id, name, like = info["ID"], info["NAME"], info["ID_LIKE"]
			break
		}
	}
	if d, ok := lookDistro(id, like); ok {
		if name != "" {
			d.Name = cleanDistroName(name)
		}
		return d
	}
	fallbackName := cleanDistroName(name)
	if fallbackName == "" {
		fallbackName = "Linux"
	}
	fallbackID := normalizeDistroKey(id)
	if fallbackID == "" {
		fallbackID = "linux"
	}
	return finishDistro(Distro{
		ID: fallbackID, Name: fallbackName,
		Primary: "#4E9AF1", Secondary: "#9B7BFF", Logo: genericLogo,
	})
}

func cleanDistroName(s string) string {
	s = strings.TrimSpace(s)
	s = strings.Trim(s, `"'`)
	if len([]rune(s)) > 40 {
		s = string([]rune(s)[:40])
	}
	return s
}

// TerminalScheme holds the terminal emulator colors reported by OSC 10, 11
// and 12 queries. Nil fields mean the terminal did not report that color.
type TerminalScheme struct {
	Background color.Color
	Foreground color.Color
	Cursor     color.Color
}

var terminalSchemeState struct {
	sync.RWMutex
	scheme TerminalScheme
}

// SetTerminalScheme records the latest polled terminal colorscheme. The System
// theme cache is invalidated only when the reported colors actually change.
func SetTerminalScheme(s TerminalScheme) {
	terminalSchemeState.Lock()
	changed := schemeKey(terminalSchemeState.scheme) != schemeKey(s)
	terminalSchemeState.scheme = s
	terminalSchemeState.Unlock()
	if changed {
		systemThemes.Range(func(key, _ any) bool {
			systemThemes.Delete(key)
			return true
		})
	}
}

// CurrentTerminalScheme returns the most recently polled terminal colors.
func CurrentTerminalScheme() TerminalScheme {
	terminalSchemeState.RLock()
	defer terminalSchemeState.RUnlock()
	return terminalSchemeState.scheme
}

// ResetTerminalScheme clears the polled terminal colorscheme. Tests use it to
// restore distro-brand fallbacks between cases.
func ResetTerminalScheme() {
	SetTerminalScheme(TerminalScheme{})
}

func colorKey(c color.Color) string {
	if c == nil {
		return ""
	}
	return hexString(c)
}

func schemeKey(s TerminalScheme) string {
	return colorKey(s.Background) + "|" + colorKey(s.Foreground) + "|" + colorKey(s.Cursor)
}

// PaletteForDistroScheme derives the System palette from the terminal's
// existing colorscheme when it is available. The terminal background,
// foreground and cursor colors provide the base surface, text and accent
// colors; the distribution's brand colors supply primary/accent identity,
// contrast-adjusted for the terminal background. Without a polled scheme it
// falls back to PaletteForDistro.
func PaletteForDistroScheme(d Distro, scheme TerminalScheme) Palette {
	if scheme.Background == nil && scheme.Foreground == nil && scheme.Cursor == nil {
		return PaletteForDistro(d)
	}
	primary, err := ParseColor(d.Primary)
	if err != nil {
		primary = rgb(0x4E9AF1)
	}
	secondary, err := ParseColor(d.Secondary)
	if err != nil {
		secondary = mix(primary, rgb(0xffffff), .55)
	}
	bg := scheme.Background
	fg := scheme.Foreground
	if bg == nil {
		// A foreground-only reply cannot describe a background. Pick a
		// contrasting base tinted by the distribution brand.
		if luminance(fg) < .35 {
			bg = mix(rgb(0xf8f7f2), primary, .05)
		} else {
			bg = mix(rgb(0x05060c), primary, .10)
		}
	}
	if fg == nil {
		if luminance(bg) > .62 {
			fg = mix(rgb(0x101018), bg, .12)
		} else {
			fg = mix(rgb(0xf5f7ff), bg, .08)
		}
	}
	light := luminance(bg) > .62
	primary = ensureBright(primary, bg)
	accent := ensureBright(secondary, bg)
	if scheme.Cursor != nil {
		cursor := ensureBright(scheme.Cursor, bg)
		// Cursor color is the terminal colorscheme's natural accent. Keep it
		// when it remains readable against the reported background.
		bgL, curL := luminance(bg), luminance(cursor)
		if (bgL > .62 && curL < .62) || (bgL <= .62 && curL > .22) {
			accent = cursor
		}
	}
	surface := mix(bg, fg, .07)
	selected := mix(surface, primary, .38)
	muted := mix(fg, bg, .45)
	border := mix(surface, fg, .20)
	success, warning, failure := rgb(0x5BE49B), rgb(0xFFC857), rgb(0xFF5D73)
	if light {
		success, warning, failure = rgb(0x087B5A), rgb(0xAA460C), rgb(0xB3263F)
	}
	return Palette{
		BG: bg, Surface: surface, Selected: selected, FG: fg, Muted: muted,
		Primary: primary, Accent: accent, Success: success, Warning: warning,
		Error: failure, Border: border, Info: mix(primary, fg, .3),
	}
}

// PaletteForDistro derives cohesive semantic colors from a distribution's
// branding. Known distributions use their brand colors; any unknown identity
// with valid hex colors also works.
func PaletteForDistro(d Distro) Palette {
	primary, err := ParseColor(d.Primary)
	if err != nil {
		primary = rgb(0x4E9AF1)
	}
	secondary, err := ParseColor(d.Secondary)
	if err != nil {
		secondary = mix(primary, rgb(0xffffff), .55)
	}
	bg := mix(rgb(0x05060c), primary, .10)
	surface := mix(bg, primary, .09)
	selected := mix(surface, primary, .38)
	fg := mix(rgb(0xffffff), primary, .06)
	muted := mix(fg, bg, .55)
	primary = ensureBright(primary, bg)
	accent := ensureBright(secondary, bg)
	if luminance(accent) < .18 {
		accent = mix(accent, fg, .45)
	}
	light := luminance(bg) > .62
	success, warning, failure := rgb(0x5BE49B), rgb(0xFFC857), rgb(0xFF5D73)
	if light {
		success, warning, failure = rgb(0x087B5A), rgb(0xAA460C), rgb(0xB3263F)
	}
	return Palette{
		BG: bg, Surface: surface, Selected: selected, FG: fg, Muted: muted,
		Primary: primary, Accent: accent, Success: success, Warning: warning,
		Error: failure, Border: mix(surface, primary, .30), Info: mix(primary, fg, .3),
	}
}

func ensureBright(c color.Color, bg color.Color) color.Color {
	// Keep brand color recognizable while preserving contrast against the base.
	bgL := luminance(bg)
	if luminance(c) < .18 {
		c = mix(c, rgb(0xffffff), .45)
	}
	if bgL > .62 && luminance(c) > .55 {
		c = mix(c, rgb(0x000000), .35)
	}
	return c
}

// systemLogoGradient colors the distribution logo with a gradient from the
// terminal's existing colorscheme, falling back to the distro-derived palette
// accent when no terminal colors have been polled yet.
func systemLogoGradient(p Palette, scheme TerminalScheme) []color.Color {
	var colors []color.Color
	add := func(c color.Color) {
		if c == nil {
			return
		}
		key := colorKey(c)
		for _, existing := range colors {
			if colorKey(existing) == key {
				return
			}
		}
		colors = append(colors, c)
	}
	if scheme.Background != nil || scheme.Foreground != nil || scheme.Cursor != nil {
		add(p.FG)
		add(p.Accent)
		add(p.Primary)
	}
	if len(colors) < 2 {
		colors = nil
		add(p.Accent)
		add(p.Primary)
	}
	if len(colors) == 1 {
		add(mix(colors[0], p.FG, .35))
	}
	return colors
}

var systemThemes sync.Map // key: detection identity -> Definition

// Normalize the distro drawings to a tight, centered silhouette before
// generating the relief. Keep the original catalogue available for export.
func reliefLogo(lines []string) []string {
	first, last := 0, len(lines)
	for first < last && strings.TrimSpace(lines[first]) == "" {
		first++
	}
	for last > first && strings.TrimSpace(lines[last-1]) == "" {
		last--
	}
	left, right := len(strings.Join(lines, "")), 0
	for _, line := range lines[first:last] {
		if strings.TrimSpace(line) == "" {
			continue
		}
		left = min(left, len(line)-len(strings.TrimLeft(line, " ")))
		right = max(right, len(strings.TrimRight(line, " ")))
	}
	out := make([]string, 0, last-first)
	for _, line := range lines[first:last] {
		line += strings.Repeat(" ", max(0, right-len(line)))
		out = append(out, line[left:right])
	}
	return out
}

// SystemDefinition builds the System theme for the current distribution. A
// cached definition is reused per detected identity so repeated lookups are
// cheap and comparable during a frame.
func SystemDefinition() Definition {
	d := DetectDistro()
	scheme := CurrentTerminalScheme()
	key := strings.Join([]string{d.ID, d.Name, d.Primary, d.Secondary, schemeKey(scheme)}, "|")
	if cached, ok := systemThemes.Load(key); ok {
		return cached.(Definition)
	}
	p := PaletteForDistroScheme(d, scheme)
	art := &Artwork{
		Kind: "fetch", Logo: reliefLogo(d.Logo), Outer: p.Accent, Inner: p.Primary,
		ShadingMode: "blocks", Light: "top-left", Spin: "xy", Speed: .85,
		Size: 1, Depth: 1.2, FPS: 24, Colors: systemLogoGradient(p, scheme),
	}
	art.fetch = buildFetch(art)
	def := Definition{
		ID: System, Label: "System · " + d.Name,
		Description: "Automatically adapts its palette and animated 3D fetch icon to " + d.Name + ".",
		Palette:     p, Effects: DefaultEffects(), Artwork: art,
	}
	var comps [ComponentCount]Style
	comps[ComponentBrand] = Style{Fg: p.Primary, Bold: true, Set: true}
	comps[ComponentHeader] = Style{Fg: p.Primary, Bold: true, Set: true}
	comps[ComponentSelected] = Style{Fg: p.BG, Bg: p.Primary, Bold: true, Set: true}
	comps[ComponentTabs] = Style{Fg: p.Accent, Bold: true, Set: true}
	comps[ComponentBorder] = Style{Fg: p.Primary, Set: true}
	comps[ComponentAccent] = Style{Fg: p.Accent, Set: true}
	def.Components = comps
	actual, _ := systemThemes.LoadOrStore(key, def)
	return actual.(Definition)
}

// DistroLogoPath returns a possible local logo file for a distribution. It is
// used only as an optional source of ASCII/Unicode art; a missing file falls
// back to the built-in logos.
func DistroLogoPath(id string) string {
	id = normalizeDistroKey(id)
	if id == "" || strings.ContainsAny(id, `/\..`) {
		return ""
	}
	for _, dir := range []string{"/usr/share/fastfetch/logos", "/usr/share/neofetch/ascii/distro"} {
		for _, ext := range []string{".txt", ""} {
			path := filepath.Join(dir, id+ext)
			if fi, err := os.Stat(path); err == nil && !fi.IsDir() {
				return path
			}
		}
	}
	return ""
}
