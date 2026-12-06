[Español](brand.md) | [English](brand.en.md)

# SourceRudder visual system

SourceRudder's current palette is **Amanecer** (see [Amanecer palette](#amanecer-palette-current)), chosen by the maintainer on 2026-12-06 for the README cover and outreach pieces. The previous palette is the indigo system seeded by `#6366F1`; it remains documented here and the existing campaign cards still use it. The detailed README hero and channel-specific campaign cards are separate assets so each public surface keeps the right crop, copy, and safe area.

## Core assets

| Asset | Use |
|---|---|
| `assets/brand/sourcerudder-hero-amanecer.png` | Current README cover (Amanecer palette), 1376x768, maintainer-approved and unmodified. |
| `assets/brand/sourcerudder-hero-master.png` | Maintainer-approved indigo-palette source artwork. Keep unchanged. |
| `assets/brand/campaign/sourcerudder-hero-indigo.png` | Previous README hero (indigo palette), 1774x887, with palette-only recoloring. |
| `assets/sourcerudder-social-preview.png` | Approved 1280x640 GitHub Social Preview upload. |
| `assets/brand/campaign/sourcerudder-{github,linkedin,youtube}-*.png` | Channel-specific Spanish campaign cards. |
| `assets/brand/campaign/sourcerudder-linkedin-carrusel-*.png` | Six-slide LinkedIn carousel. |
| `assets/brand/campaign/sourcerudder-icono-master.png` | Square and circular-safe campaign icon. |
| `assets/brand/campaign/sourcerudder-logo-horizontal.png` | Transparent campaign lockup. |
| `assets/brand/sourcerudder-{mark,lockup}.svg` | Editable indigo vector masters. |
| `assets/brand/gentle-ai-banner.webp` | Maintainer-approved official Gentleman Programming recognition visual. |

## Amanecer palette (current)

Palette chosen by the maintainer on 2026-12-06 for the README cover and for outreach pieces (video included). Reference image: `assets/brand/sourcerudder-hero-amanecer.png`. The "measured" values come from sampling that image; the "design" values are the ones requested from the generator. Use the design values as the source of truth for new pieces.

### Brand colors (design)

| Role | Name | Hex | Use |
|---|---|---|---|
| Main background | Night indigo | `#1E1B4B` | Background of every piece |
| Deep background | Midnight blue | `#0D0E33` | Edges, corners, text areas |
| Accent 1 | Coral | `#FB7185` | Gradient start, icons, highlights |
| Accent 2 | Amber | `#FBBF24` | Gradient end, glow, warm light |
| Primary text | White | `#FFFFFF` | Title and tagline |
| Secondary text | Lavender | `#AFACC8` | Subtitle and supporting text |

### Colors measured in the image

| Area | Hex |
|---|---|
| Background, corners | `#0D0E33` |
| Background, top left | `#10113C` |
| Planet (ground) | `#141239` |
| "Rudder", gradient start | `#EB6266` |
| "Rudder", gradient middle | `#EB885B` |
| "Rudder", gradient end | `#ECA44E` |
| Glow, outer edge | `#A54359` |
| Glow, middle area | `#BA4A5A` |
| Horizon line | `#E49A7F` |
| Robot eye, light | `#FEF2D2` |
| Robot eye, ring | `#DE9363` |
| Label fill | `#1E1A3A` |
| Label border | `#A5768A` |
| Icon background | `#332E5B` |
| Icon stroke | `#CB9DB2` |
| Subtitle | `#AFACC8` |

### Gradients

- **Brand** (the word "Rudder", highlights): from coral `#EB6266` through orange `#EB885B` to amber `#ECA44E`, left to right.
- **Sunrise glow**: bright warm center `#FEF2D2`, passing through coral `#BA4A5A` and fading into the background `#0D0E33`. It rises from behind the robot, over the horizon.
- **Background**: from `#10113C` to `#0D0E33`, nearly flat.

### Usage rules

- The background is always dark; the warm color goes only in accents and light, never as a full background.
- "Source" in white, "Rudder" with the brand gradient.
- The robot is white, with details and lights in coral and amber.
- Labels: dark fill, thin warm border, white text.
- Do not mix with the violet of the previous indigo palette.

### Fixed copy

- Title: SourceRudder
- Tagline: Steer every search. See every source.
- Subtitle: Self-hosted research infrastructure for AI agents
- Labels: 30 MCP tools · 17 search surfaces · No API keys

## Rebuild

Run `scripts/export-brand-assets.sh` to rebuild and atomically publish the raster matrix. It requires ImageMagick, Python 3 with Pillow, and Noto Sans Regular/Bold. The exporter runs `scripts/build-campaign-assets.py` inside its staging directory before swapping the completed asset tree into place.

`assets/brand/manifest.json` records the full inventory, limits, generator, source issue, and third-party provenance. `assets/brand/campaign/manifest.json` records the exact campaign copy and SHA-256 for every deliverable.

## Provenance and boundaries

The campaign generator reads only `sourcerudder-hero-master.png`; rejected standalone key-art drafts are not project inputs. Keep product counts and wording tied to tested contracts. Do not add provider marks, endorsements, partnership claims, or fabricated metrics.

`gentle-ai-banner.webp` is an exact copy of the [official Gentleman Programming asset](https://gentlemanprogramming.com/branding/gentle-ai-banner.webp), supplied and approved by the maintainer for this acknowledgement. Only resize or crop it; do not recolor, redraw, retouch, restyle, or overlay text. The surrounding acknowledgement states the non-affiliation boundary.

GitHub Social Preview is repository metadata. After approving the tracked image, upload it separately in repository settings and verify the public Open Graph result.

## Community recognition

[![Official Gentle-AI banner](assets/brand/gentle-ai-banner.webp)](../ACKNOWLEDGEMENTS.en.md#community-recognition)

SourceRudder recognizes the teaching and community behind [Gentleman Programming](https://gentlemanprogramming.com/#install). The linked acknowledgements include its official GitHub and Alan Buscaglia's LinkedIn profile without implying endorsement or affiliation.
