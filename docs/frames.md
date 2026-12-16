# Terminal captures

## Matte workspace

These SVGs export the terminal cell colors and text from deterministic Go fixtures. Font metrics depend on the viewer. [Plain dashboard](frames/dashboard.txt) · [Room](frames/room.txt) · [Compact](frames/compact.txt)

![Workspace overview](frames/overview.svg)

![AgenticChat](frames/chat.svg)

![Request review](frames/inbox.svg)

![New workspace](frames/dashboard.svg)

![Structured session](frames/session.svg)

![Room](frames/room.svg)

![Session actions](frames/context.svg)

![Usage dashboard](frames/usage.svg)

![Saved sessions](frames/library.svg)

![Workspace activity](frames/stats.svg)

![Compact](frames/compact.svg)

## Character workspaces

These captures show the shared workspace with reduced motion enabled.
The narrower view keeps all three tabs at full width and places the artwork
beside the activity cards. See the [artwork credits and terms](../ARTWORK.md).

| Theme | 132 × 32 | 96 × 24 |
|---|---|---|
| Miku | [Wide](frames/miku.svg) | [Compact](frames/miku-compact.svg) |
| Teto | [Wide](frames/teto.svg) | [Compact](frames/teto-compact.svg) |
| Kagamine | [Wide](frames/kagamine.svg) | [Compact](frames/kagamine-compact.svg) |
| GUMI | [Wide](frames/gumi.svg) | [Compact](frames/gumi-compact.svg) |

## Earlier releases and optional artwork

The production binary ran in Linux PTYs with isolated homes and fixture
agents. Charm CVT decoded the emitted terminal stream. These images render
the resulting cells in DejaVu Sans Mono, without the hardware cursor.
The simulated messages and CLI names demonstrate routing and layout.

Hatsune Miku, Kagamine Rin and Kagamine Len © Crypton Future Media, Inc.
2007. These fan animations depict Crypton Future Media, Inc.'s characters under
the [Piapro Character License](https://piapro.jp/license/pcl). GUMI (Megpoid)
© INTERNET Co., Ltd. Kasane Teto © 線, 小山乃舞世 and TWINDRILL. See
[separate artwork terms](../ARTWORK.md).

All captures were generated from terminal cells. The PNG files contain only
image data and a background color chunk; no EXIF, text metadata, footage or
font files are embedded. Screenshots that include a character remain subject
to the corresponding character terms in [ARTWORK.md](../ARTWORK.md).

## Hatsune Miku startup and welcome at 96 × 24

![Wink and foreground gesture during discovery](frames/intro.png)

![Agent and mode selection](frames/home.png)

![Directory completion and suggestions](frames/directory.png)

## Shared sessions and settings at 96 × 24

![Two local mock ACP members responding in order](frames/shared.png)

![Searchable preferences and current values](frames/settings.png)

## Kasane Teto at 96 × 24

![Kasane Teto in her slate-blue and rose uniform on the dashboard](frames/teto.png)

![Startup after relaunch with the saved preference](frames/teto-startup.png)

## Kagamine exchange at 96 × 24

These frames come from one continuous dashboard run.

![Rin waving with both hands raised](frames/rin.png)

![Rin turning into the portal](frames/enter.png)

![Portal during the handoff](frames/portal.png)

![Len with a swept forelock and tie](frames/len.png)

## GUMI and dashboard tabs

![Microphone and wink on Start at 96 × 24](frames/gumi.png)

![GUMI with her arms outstretched](frames/spread.png)

![Resume at 96 × 24](frames/resume.png)

![Resume at 46 × 12](frames/resume-compact.png)

## Native mode at 80 × 20

![The child receives the slash command directly](frames/native.png)

## Structured mode at 100 × 28

![Structured response and tool output](frames/conversation.png)

![Review with a pending approval](frames/approval.png)

![Filtered slash commands](frames/palette.png)

## Compact layout at 46 × 12

![Compact completion menu after resize](frames/compact.png)
