# License and attribution guide

Agentic is an independent terminal orchestration project maintained by
[golune](https://github.com/golune/agentic). The software is source available.
This guide points to controlling texts and does not grant rights.

| Material | Where to look |
|---|---|
| Original Agentic work, including supervision, room scheduling, the new room journal and branching mark | [LICENSE](../LICENSE) and [NOTICE](../NOTICE) |
| Retained Crush UI and helper adaptations | File mapping in [NOTICE](../NOTICE), [pinned license](../third_party/crush/LICENSE.md) and source headers, including the separate Kujtim Hoxha MIT notice |
| Custom artwork fetch adaptation | [ISC notice](../third_party/fetch/LICENSE) |
| Linked modules, Go runtime and supplemental notices | [Third-party notices](../THIRD_PARTY_NOTICES.txt) |
| Optional character themes and screenshots | [Artwork terms and credits](../ARTWORK.md) |
| Separately installed agents and services | [Integration catalogue](integrations.md) and each vendor's terms |

The FSL-1.1-MIT grant covers Permitted Purposes. Read the three Competing Use
conditions before commercial distribution. Keep copyright notices and include
the terms or a link when redistributing covered work. The additional MIT grant
takes effect for each version two years after its licensor makes it available.
Track upstream and Agentic dates separately. A later grant does not change
separate character rights. See the [FSL overview](https://fsl.software/)
and the versioned texts above.

For release packaging, carry the license, NOTICE, both pinned third-party
licenses, third-party notices and artwork credits. Check the actual binary
with `go version -m`. The [historical audit](licensing.md) records outstanding
questions about the original licensor and contributor authority, availability
dates, historical grants, commercial use and character permissions. Confirm
those facts before relying on a conversion date or publishing under changed
conditions. Interface changes leave the provenance of retained code intact.

## Design history

| Revision | Change |
|---|---|
| `2cd2d04` | The starting tree included adaptations from the pinned Crush source, including a spinner, clock, list, gradients and frame cache. |
| `a9ab7c8` | The branching mark, matte palette, event surfaces and dashboard established the current visual identity. |
| `7f003c3` | A single activity cell replaced the former spinner, cache and synchronization helpers. |
| `ec79310` | Agentic integrated frame scheduling into its motion controller. The standalone clock file was retired. The workspace now groups rooms, colors native terminals and places session context beside the composer. |
| `178b515` | The Graphite toolbar, workspace overview, conversation composer and inbox use Agentic’s cell surfaces. The branching mark remains in the repository and other themes. |

Crush is a historical design reference and remains available as an optional
external CLI. Agentic retains attributed code in the frame renderer, list,
completion and gradient helpers. The source headers and [NOTICE](../NOTICE)
trace this material. The historical audits describe earlier revisions.
