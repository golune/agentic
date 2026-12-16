# Theming Agentic

Agentic themes are data, not code. Every built-in and user theme resolves
through the same renderer: semantic palette roles, per-component styles,
visual effects, and an artwork slot. You can create, modify, validate and
share themes as plain JSON files without editing Agentic.

## Default appearance

`/theme matte` selects the default near-black palette. Previously selected
theme IDs continue to load. The branching symbol has a plain ASCII variant
for TERM=dumb or AGENTIC_ASCII=1. Other interface glyphs still require UTF-8.
Use `/animations off` for static rendering. The default matte dashboard clock
sleeps when idle. Input and tab transitions use a 160 ms default.

## Quick start

1. Create `~/.config/agentic/themes/` if it does not exist.
2. Copy [examples/example-theme.json](examples/example-theme.json) into that
   directory. It is ready to use with the id `example-theme`; change its
   `"id"` to a unique lowercase name if you want a separate variant.
3. Run `/theme reload`, then `/theme example-theme` (or your new id). The
   interface changes immediately; no restart is needed.
4. Edit the file, run `/theme reload`, and switch again to see changes.
5. Run `/theme validate path/to/theme.json` to check a file before sharing.

The standard directory is beside the configuration file. With the default
`~/.config/agentic/agentic.json`, that is `~/.config/agentic/themes/`.

Set `AGENTIC_THEME_DIR` to use a different directory:

```sh
AGENTIC_THEME_DIR="$HOME/dotfiles/agentic-themes" agentic
```

Files with `.json` or `.theme` extensions are read. Invalid files are skipped
with an explanatory notice; valid files still load. A configured theme that
cannot be found or its artwork is unavailable falls back to `dark`.

## Runtime commands

| Command | Effect |
| --- | --- |
| `/theme` | Reload the user directory, then show all built-in and user themes |
| `/theme <id>` | Switch immediately and record the selection |
| `/theme system` | Detect the current Linux distribution and apply its adaptive theme |
| `/theme reload` | Rescan the user theme directory and report loaded themes/errors |
| `/theme validate <file>` | Validate one JSON theme file and report its id and label |

`/theme` and `/theme <id>` can also be reached from the settings theme row.
Theme selection is saved like other preferences.

## Minimal theme

```json
{
  "id": "ocean",
  "label": "Ocean",
  "palette": {
    "bg": "#06131c",
    "fg": "#e6f7ff",
    "primary": "#38bdf8",
    "accent": "#5eead4"
  },
  "components": {
    "header": { "fg": "accent", "bold": true },
    "selected": { "fg": "bg", "bg": "primary", "bold": true }
  },
  "effects": {
    "scanlines": false,
    "glow_speed": 2.5
  }
}
```

An `id` is enough. Any palette roles you set are used directly; missing
roles are derived from the colors you provide.

## Theme file reference

All top-level fields are optional except `id`.

| Field | Type | Meaning |
| --- | --- | --- |
| `id` | string | Required, 1–64 characters: lowercase letters, digits, `-`, `_`. Built-in ids are reserved |
| `label` / `name` / `title` | string | Display name; falls back to `id` |
| `description` | string | Short description |
| `light` | boolean | Light-terminal hint; otherwise inferred from background luminance |
| `palette` | object | Semantic color roles, see below |
| `components` / `styles` | object | Per-component style overrides; both aliases are accepted |
| `effects` | object | Motion/visual effect settings |
| `artwork` | object | Animated `frames` or 3D `fetch` artwork |

Unknown custom JSON fields are ignored by the decoder, so metadata notes can
be kept in the file. Unknown palette roles and component names are rejected
so typos do not silently do nothing.

### Color formats

Any color field accepts:

- `#rrggbb` or `#rgb`
- `rgb(12, 34, 56)` with values 0–255
- Named colors: `black`, `white`, `red`, `green`, `yellow`, `blue`, `magenta`, `purple`, `cyan`, `orange`, `pink`, `gray`, `grey`, `silver`, `teal`, `lime`, `indigo`, `violet`

Style fields and palette values also accept semantic tokens: `bg`,
`surface`, `selected`, `fg`, `muted`, `primary`, `accent`, `success`,
`warning`, `error`, `border`, and `info`. Friendly aliases such as
`background`, `foreground`, `text`, `highlight`, `brand`, `secondary`,
`danger` and `line` also work.

### Palette roles

| Role | Purpose |
| --- | --- |
| `bg` | Main background |
| `surface` | Panels, cards, code blocks, dialogs |
| `selected` | Selection fill |
| `fg` | Main text |
| `muted` | Secondary text and hints |
| `primary` | Brand/header focus color |
| `accent` | Secondary highlight and link color |
| `success` | Success and completed states |
| `warning` | Warnings and pending states |
| `error` | Errors and failures |
| `border` | Rules, borders and dividers |
| `info` | Informational emphasis |

Missing roles are derived from the provided colors. For predictable results,
set all twelve roles; [examples/example-theme.json](examples/example-theme.json)
sets every role and component override.

### Per-component styles

Each entry in `components` (or `styles`) accepts:

| Field | Type | Meaning |
| --- | --- | --- |
| `fg` / `foreground` / `color` | color or token | Text color |
| `bg` / `background` | color or token | Background color; omit for transparent |
| `bold`, `italic`, `underline`, `faint` (or `dim`) | boolean | Text attributes |

Styleable component names:

`brand`, `header`, `status`, `footer`, `sidebar`, `tabs`, `list`,
`selected`, `editor`, `composer`, `menu`, `dialog`, `border`, `chat`,
`user`, `assistant`, `tool`, `decision`, `reasoning`, `error`, `warning`,
`success`, `muted`, `accent`.

Friendly aliases include `logo`/`wordmark` (brand), `title`/`topbar`
(header), `selection`/`highlight` (selected), `input` (editor), `prompt`
(composer), `picker` (menu), `modal` (dialog), `conversation` (chat),
`agent`/`reply` (assistant), `thinking` (reasoning), `danger` (error), and
`dim`/`subtle` (muted).

Overrides are applied by the renderer without theme-specific branches in UI
code. Markdown content, diff/tool panels, dialogs, text inputs and selection
highlights also resolve their colors through the active palette.

### Effects

| Field | Type | Default | Meaning |
| --- | --- | --- | --- |
| `particles` | boolean | `true` | Ambient drifting particles |
| `waveform` | boolean | `true` | Animated waveform in the header/art area |
| `glow` | boolean | `true` | Pulsing glow accents |
| `trails` | boolean | `true` | Trailing motion on accents and particles |
| `scanlines` | boolean | `false` | Subtle scanline overlay |
| `particle_glyphs` | string | built-in glyph set | Up to 32 runes used for particles |
| `glow_speed` | number | `3` | Clamped to 0.2–20 |
| `trail_length` | integer | built-in | Clamped to 1–40 |

Motion presets (`off`/`reduced`, `minimal`, `normal`, `maximal`) and the frame
rate ceiling still apply. Reduced motion stops the clock and skips startup
art, regardless of theme artwork. Effects never require a truecolor terminal;
colors degrade through the terminal's existing color handling.

## Artwork

Set one `artwork` object. If `type`/`kind` is omitted, `frames` is inferred
when `frames` is present and `fetch` when `logo` is present.

### Animated frames (`"type": "frames"`)

```json
{
  "type": "frames",
  "frames": [
    "  /\\  \n <  > \n  \\/  ",
    "  /\\  \n <  > \n  /\\  "
  ],
  "fps": 6,
  "colors": ["primary", "accent"],
  "color_cycle": true
}
```

| Field | Limits / meaning |
| --- | --- |
| `frames` | Required; 1–256 plain-text frames; each up to 60 lines |
| `fps` | Animation rate, 1–60 (default 8) |
| `colors` | Up to 12 gradient colors/tokens (default `primary`, `accent`) |
| `color_cycle` | Boolean; cycle gradient over time (default `true`) |

Frames are stripped of terminal control characters and validated as UTF-8.
They are centered and clipped to the available art region, so any terminal
size works.

### Animated 3D fetch artwork (`"type": "fetch"`)

This reuses Agentic's 3D relief renderer, adapted from
[areofyl/fetch](https://github.com/areofyl/fetch). Supply the logo as rows of
ASCII/Unicode shading; brighter cells become taller relief, rotate in 3D,
and are lit and shaded with a z-buffer.

```json
{
  "type": "fetch",
  "logo": [
    "  █████  ",
    " ██   ██ ",
    " ███████ ",
    " ██   ██ ",
    " ██   ██ "
  ],
  "outer": "accent",
  "inner": "primary",
  "colors": ["fg", "primary", "accent"],
  "shading_mode": "blocks",
  "light": "top-left",
  "spin": "xy",
  "speed": 1,
  "size": 1,
  "depth": 1.2,
  "solid_edges": false
}
```

`logo` may be an array of lines or one newline-separated string. Limits:
1–64 lines, each at most 128 columns.

| Field | Values / meaning |
| --- | --- |
| `outer` | Color/token for the outside relief when `colors` is omitted (default `accent`) |
| `inner` | Color/token for brighter/highlight relief when `colors` is omitted (default `primary`) |
| `colors` | Optional up to 12 color/token gradient stops painted across the logo, replacing `outer`/`inner` |
| `shading_mode` | `ascii`, `blocks`, or `sextants` (default `ascii`) |
| `shading` | Optional custom ASCII ramp of up to 32 runes; implies `ascii` mode |
| `light` | `top-left`, `top-right`, `top`, `left`, `right`, `front`, `bottom-left`, `bottom-right` (default `top-left`) |
| `spin` | Any non-empty combination of `x`, `y`, `z` (default `xy`) |
| `speed` | 0–10 (default 1; 0 means default) |
| `size` | 0.5–5 (default 1) |
| `depth` | 0.1–10 (default 1) |
	| `solid_edges` | Boolean; fill outer silhouettes more solidly |

Rendering cost scales with the logo dimensions and the visible art slot.
Fetch artwork uses the same centered 8:3 art slot as the character themes:
its size scales with the terminal, caps at 24 rows, and clips to the art
pane. It runs through the existing single animation clock and frame-rate
ceiling, so motion settings still control update frequency.

## Default showcase and example theme

`/theme miku` is the character showcase. It combines
the cyan and sakura palette with the animated Hatsune Miku character, live
effects and runtime theme switching.

The standalone example theme is [examples/example-theme.json](examples/example-theme.json)
with the id `example-theme`. It is not shipped as a built-in theme; copy it
into your theme directory to use or customize it. It demonstrates:

- A complete independent neon palette (`#050711` background, cyan primary,
  magenta accent, mint success, amber warning, pink error).
- Component overrides for header, footer, tabs, selected rows, editor,
  composer, menu, dialog, border, chat roles and semantic accents.
- Effect tuning: glow speed, trail length, scanlines, particles, waveform,
  and custom particle glyphs.
- Eight procedural 32 × 12 frames: a scanline synthwave sun over a moving
  perspective grid with twinkling stars, played at 7 fps with color cycling.

`/theme example-theme` works after copying the file into your theme directory.

## System theme and distribution detection

`/theme system` detects the distribution and builds a palette and 3D logo
automatically.

Detection order:

1. `AGENTIC_DISTRO` environment variable (useful for previews/tests).
2. `/etc/os-release` fields `ID`, `NAME`, `ID_LIKE`; then
   `/usr/lib/os-release` if the first file is missing or unreadable.
3. `AGENTIC_OS_RELEASE` can point to a specific os-release file instead.

Recognized identities include Ubuntu, Debian, Fedora, Arch Linux, Gentoo,
NixOS, openSUSE (including Tumbleweed/Leap), Alpine, Void Linux, Manjaro,
Linux Mint, Pop!_OS, elementary OS, Kali Linux, CentOS/RHEL, Rocky Linux,
AlmaLinux, Solus, EndeavourOS and Chimera Linux.

The System theme polls the terminal's colorscheme with OSC 11/10/12 queries
for background, foreground and cursor colors. It requests them when System is
selected and re-polls every two seconds while it stays active. Background
and foreground become the base surface and text colors; the cursor color is
used as the accent when it remains readable. The distribution's primary and
secondary brand colors are contrast-adjusted for the terminal background and
provide remaining accents, selection, border and muted roles. When the
terminal does not report colors, the palette falls back to the existing
brand-derived dark/light scheme.

The System artwork is an animated 3D fetch icon using the distribution's
built-in plain-text logo, rendered with quadrant blocks (`"shading_mode":
"blocks"`). The logo is colorized with a gradient built from the polled
terminal colorscheme (foreground, cursor/accent and distro primary), with
distro accent/primary as fallback. The renderer trims empty margins and centers each
distribution silhouette in the character artwork slot. A small rocking
motion around the x and y axes keeps the face visible. On taller screens
a fixed caption identifies the distribution. Custom fetch art keeps its
configured rotation. The System palette also applies to embedded terminals.

Fallbacks:

- Unknown distribution: uses its reported name (or `Linux`) and ID with a
  neutral blue/violet palette and generic Linux icon.
- Unknown hex brand colors: derived primary/secondary fallback.
- Missing os-release, missing logo, or invalid branding: generic Linux
  identity and built-in icon; startup is not blocked.
- Terminal does not answer OSC color queries: the System palette and logo
  fall back to distro branding instead of blocking or showing errors.
- No runtime asset downloads are needed. Set `AGENTIC_DISTRO=ubuntu` (or
  another id) to preview a distribution's System theme.

### Native terminal colors

Agentic remaps the visible terminal cells after emulation. Standard ANSI
red, green and yellow use the error, success and warning colors. Indexed
and truecolor output is approximated with the theme palette, including
neutral backgrounds. This affects standalone and room terminals. It can
reduce color distinctions in applications that use custom RGB palettes.
Changing themes repaints the viewport without restarting the CLI or
rewriting its history.

## Sharing themes

Share the JSON file directly; it has no external references. For a theme
collection, publish a directory of `*.json` files and tell users to place
them in `~/.config/agentic/themes/` and run `/theme reload`. Keep the `id`
unique across the collection. Built-in IDs (`matte`, `miku`, `teto`, `kagamine`,
`gumi`, `system`, `dark`, `light`, `charm`) are reserved.

If a theme includes artwork you did not create, include its attribution and
license with the theme. The built-in System theme's fetch renderer is
adapted from [areofyl/fetch](https://github.com/areofyl/fetch), copyright
(c) 2026 areofyl, ISC license; see [LICENSE](../LICENSE),
[third_party/fetch/LICENSE](../third_party/fetch/LICENSE) and
[NOTICE](../NOTICE).

## Validation and troubleshooting

- `/theme validate <file>` reports the parsed id and label or the exact error.
- Invalid JSON, unknown components/palette roles, bad colors, unsafe control
  characters in artwork, and out-of-range artwork/effect values are rejected.
- A valid theme in a directory with an invalid sibling still loads; the error
  is reported by `/theme reload` and startup continues.
- If a selected custom theme is deleted, Agentic falls back to `dark` and
  keeps running.
- Artwork runs through the existing clock and motion presets. In reduced/off
  motion it stays static; this is expected.
- `AGENTIC_THEME_DIR` affects discovery; `AGENTIC_DISTRO` and
  `AGENTIC_OS_RELEASE` affect distribution detection for the System theme.
- The System theme refreshes automatically when the terminal colorscheme
  changes. If colors do not change, the polled palette stays cached.
