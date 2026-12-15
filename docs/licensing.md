# Publication and attribution audit

Reviewed 2026-12-14 against the Agentic history through `b6340e7`, the
subsequent notice corrections and revised character rendering. This is a
provenance review. **Review remaining third-party rights before
release.** No permissions were requested externally.

## Software provenance

The only repository in the local reference directory was
[Crush at 46995314c5553e96f72e73a48e8d2ab1cc8feb34](https://github.com/charmbracelet/crush/tree/46995314c5553e96f72e73a48e8d2ab1cc8feb34).
Its working tree was clean. The supplied license matched that revision's
[LICENSE.md](https://github.com/charmbracelet/crush/blob/46995314c5553e96f72e73a48e8d2ab1cc8feb34/LICENSE.md)
byte for byte. The [archival copy](../third_party/crush/LICENSE.md) has SHA-256
`3faa5d4f3a51f07e4963b993f27af4b9344d7c509fa20aa856dd878788ba5f18`.
The root [LICENSE](../LICENSE) adds a single Agentic notice for original
contributions. It retains the upstream grants, including Kujtim Hoxha's
separate MIT text. The dates in that notice identify credited work.

Comparison of Go sources and existing attribution comments identified
11 directly reused or adapted files. The four list files retain upstream
bodies, while the other seven include near copies and extracted routines.
[NOTICE](../NOTICE) maps the paths and records additional implementation
references. The direct reuse entered this history principally in
`c65fe46` and `538648f`. Crush's separately MIT-licensed paintbrush
package (Jordan Ella) is outside the matched paths and the build.
No other copied reference repository was identified. Source comparison
cannot establish independent authorship of every line.

### Timing and earlier claims

Crush [adopted FSL in 2025](https://github.com/charmbracelet/crush/commit/2562b0dc79221a85c5e637d0a003a2b3ba656644)
and [updated its notice in 2026](https://github.com/charmbracelet/crush/commit/8c9eb4718f0767549a13b895e61cd6b7882d7128).
The checked-out revision is dated 2026-12-12. The [FSL](https://fsl.software/)
restricts competing commercial uses while allowing other purposes, including
internal use. Keep the terms or a link to them and all copyright notices
when redistributing covered code or derivatives. Respect the trademark
clause and avoid implying official sponsorship.

The two-year clock runs per version from its licensor's availability date.
For example, **if** that exact Crush version was first made available on
2026-12-12, its additional MIT grant would take effect on 2028-12-12.
Commit timestamps alone do not prove release dates. Record evidence of
each actual release, including the first public Agentic version. Do not
use the root license edit, a fork date or one blanket conversion date.

The initial Agentic commit `25c86e1` used MIT wording. Later commits
retained it while incorporating FSL material. The earlier blanket claim
about Crush was incorrect. This correction does not rescind valid earlier
MIT grants for independently owned code or cure any prior distribution.
Before publishing the history, confirm contributor authority to offer
original contributions under FSL, check past recipients and provide
corrected notices if needed. Older Git trees still contain the old claims.
Review whether distributing those revisions requires additional notices
or permission. No historical commits have been rewritten.

## Components and binaries

The Linux amd64 build with Go 1.27.3 and CGO disabled reports 36 dependency
modules. The module list and exact versions are in [NOTICE](../NOTICE).
The [license bundle](../THIRD_PARTY_NOTICES.txt) contains their license
files and shipped notices, Go terms and supplemental notices from source
headers. The review covered the module cache, build metadata, selected
Go and assembly files, embedded assets and dependency documentation.
Modules appearing only in the broader module graph were not treated as
distributed runtime components. Recheck if vendoring or changing targets.

- Carry permissive copyright, permission and disclaimer texts with releases.
  Keep the Go patent grants, Unicode notices, the font's OFL and applicable
  non-endorsement conditions. No third-party component is relicensed by
  the root grant.
- [CVT v1.0.0](https://github.com/charmbracelet/cvt/tree/dc8a47660f0521d839f9c19921797ea61a0efe17)
  ships an Apache-2.0 LICENSE and a matching NOTICE. Its README license
  hyperlink points to Crush instead. The inventory follows CVT's own
  files. Confirm that discrepancy with upstream before release, carry
  both files' contents and mark any future modifications to CVT.
- [Chroma](https://github.com/alecthomas/chroma/tree/v2.14.0) credits
  Pygments conversions and includes Liberation Mono in its SVG formatter.
  The OFL text and reserved names come from that source. The license
  bundle also includes supplemental Pygments and Microsoft notices for
  Chroma and regexp2. Exact historical source imports were not identified.
  Confirm these if distributing the upstream sources or modified copies.
- The production build uses terminal glyphs. No voicebank,
  soundtrack, game footage, standalone font file or agent executable is
  shipped in the Git tree. Runtime dependencies can carry their own data.

## Visual rights review

[ARTWORK.md](../ARTWORK.md) separates the depicted characters from the
software license. The maintainer plans to publish as an individual
on GitHub, free of charge and without a commercial offering. On that basis,
the individual fan-work provisions below are relevant. Recheck if distribution
moves to an organization or involves compensation, sponsorship or promotion.

The procedural artwork is implemented in [internal/theme](../internal/theme)
and displayed by [the half-block renderer](../internal/tui/idol.go).
The character guidelines do not confer rights to any separate creative
expression owned by other artists.

| Artwork and implementation | Rights assessment and next check |
|---|---|
| Hatsune Miku (`miku.go`), Rin and Len (`kagamine.go`) | The [PCL](https://piapro.jp/license/pcl), articles 3–4, permits creators to distribute their own qualifying fan works without charge or commercial purpose. It limits its application to the embedded character element and bars sublicensing the character rights. Follow the [credit guidance](https://piapro.jp/license/character_guideline). [CC BY-NC 3.0](https://piapro.net/intl/en_for_creators.html) separately covers specified official illustrations. |
| Portal (`kagamine.go`) | A third-party animated TV clip bearing an Adult Swim mark informed the vortex motion. The terminal spiral uses original geometry and colors. Verify provenance and any protected expression in the choreography. No rights in the clip or branding have been established. |
| Teto (`teto.go`) | Kasane Teto is credited to 線, 小山乃舞世 and TWINDRILL. [Character terms](https://kasaneteto.jp/guideline/character.html) adapt the Piapro framework. Check how the terms apply to software and any separate rights of other artists. |
| GUMI (`gumi.go`) | INTERNET Co., Ltd.'s [guidelines](https://www.ssw.co.jp/products/vocal/character_guideline.html), articles 2–3, permit non-commercial distribution by individuals and fan circles. Its [examples](https://ssw.co.jp/products/character_usecase/) include fan art, free online works and apps. Companies, other organizations and commercial uses including promotion require separate permission. |

The [20 captured terminal frames](frames.md) were generated from local
fixture runs with DejaVu Sans Mono. The screenshots contain rendered
glyphs, with no font files attached. Review the following paths under
`docs/frames/` together with README previews and prior Git revisions.

- Hatsune Miku appears in `home.png`, `intro.png` and `directory.png`.
- Teto appears in `teto.png` and `teto-startup.png`.
- Rin, Len or their portal appear in `rin.png`, `len.png`, `enter.png`
  and `portal.png`.
- GUMI appears in `gumi.png`, `spread.png` and `resume.png`.
- `approval.png`, `compact.png`, `conversation.png`, `native.png`,
  `palette.png`, `shared.png`, `settings.png` and `resume-compact.png` show interface or fixture data.
  Check future captures for private paths, real prompts and third-party UI.
- No separate stock logo or icon pack was identified. The wordmark,
  notes, particles and waveform are drawn in code.

**Before publication**, record the basis for relying on the published
guidelines. Separate approval is unnecessary for uses already permitted
by the applicable terms. Identify any protected material actually reused
from third-party references and verify its permission separately.
Include editable code, compiled art, documentation, Git history, forks
and the future MIT grant in that review. Artwork restrictions may be narrower than the software permissions.
The future software grant does not expand those rights. If clearance is
unavailable, obtain permission or prepare a separately cleared distribution
with replacement art. Selecting a neutral theme still ships the other
sprites. Removing screenshots only from the latest tree leaves earlier
copies reachable. Preserve the private history pending that decision.

## Fetch artwork license review

The System theme renders its animated, gradient-colored, block-shaded 3D
distribution icon with `internal/theme/fetch.go`, adapted from
[areofyl/fetch](https://github.com/areofyl/fetch), copyright (c) 2026
areofyl. Upstream is ISC-licensed; the full ISC text and copyright notice
are retained in `LICENSE` and `third_party/fetch/LICENSE`, with provenance
in `NOTICE`. The adaptation retains attribution comments and changes only
the glue needed to render Agentic's logo strings and palette colors.

## Repository and release checks

A path and pattern scan of 182 reachable blobs through `b6340e7` found no
tracked local reference tree, session store or obvious matching
API secrets, private keys or credential URLs. The PNGs were checked for
embedded metadata. These checks cannot exclude every secret. The ignored
local configuration, executable and agent state still exist on disk.
Package only explicit release inputs. Avoid archiving the working directory.

1. Confirm the public repository URL. The existing module
   path is `github.com/kilocode/agentic`. Verify ownership before presenting
   this as the public install path. No Git remote was configured during review.
2. Check `git status --ignored --short`, `git ls-files -ci --exclude-standard`
   and the actual release archive. Scan all intended branches and tags,
   including historical commits and author metadata, before publishing.
3. Run `go mod verify`, rebuild, and compare `go version -m ./agentic` with
   NOTICE. Refresh the texts from every changed module's LICENSE, COPYING,
   NOTICE, PATENTS and embedded notices. Review new dependencies individually.
4. Include LICENSE, NOTICE, third_party/crush/LICENSE.md,
   third_party/fetch/LICENSE and THIRD_PARTY_NOTICES.txt in source and binary
   packages. Include ARTWORK.md with the artwork. Record the release date and
   rights decisions.
