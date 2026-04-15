# Design System — DPU Offload Platform

## Product Context
- **What this is:** Public cloud DPU offload orchestration platform. Tenants declare networking, security, RDMA, and storage intent; the platform realizes it on BlueField, Intel IPU, and Xsight DPUs.
- **Who it's for:** Platform SREs and cloud ops engineers (operator dashboard); cloud tenants (console integration); senior infrastructure developers consuming the API (developer portal).
- **Use register:** Calm, precise, load-bearing. This runs customer networks; the UI should respect that. Built to be legible at 3am for on-call users.
- **Reference peers:** Datadog, Grafana, Cloudflare dashboard, Stripe dashboard, Tailscale admin, Temporal Console, Fly.io docs.

## Surfaces in Scope
- **(A) Operator fleet dashboard** — platform ops view of DPU fleet health, intent status, drift alerts, attestation events.
- **(C) Developer portal / docs** — API reference, SKU catalog docs, runbooks, tutorials.

## Surface NOT in Scope
- **(B) Tenant cloud-console view** — conforms to the host cloud's existing design system (AWS, GCP, Azure, or proprietary cloud console). Do not invent visual identity for B. Where cloud-console integration requires representing DPU-platform concepts, inherit host conventions and reference this document only for terminology and data formats, not visual treatment.

## Aesthetic Direction
- **Direction:** Instrument-grade. Quiet, precise, technically literate. No ornament. Not playful, not luxury, not editorial.
- **Decoration level:** Minimal. Typography and grid do the work. No illustration, no gradients, no decorative imagery.
- **Mood:** A well-designed cockpit. Dense information, clear hierarchy, every element earns its pixels.

## Typography

All surfaces share a single family system. No serif accents.

| Role | Font | Loading |
|---|---|---|
| UI, body, all headings | **Geist** (400, 500, 600, 700) | Google Fonts |
| Data, tables, monospace labels, counters, addresses | **Geist Mono** (400, 500) with `font-variant-numeric: tabular-nums` | Google Fonts |
| Code blocks (dev portal) | **JetBrains Mono** (400, 500) | Google Fonts |

**Tabular numbers are required** anywhere the UI renders an IP address, UUID, RFC-1123 resource name, counter, timestamp, or MAC address. Variable-width breaks alignment in tables and is a bug.

### Type scale (modular, 1.25 ratio, 16px base)
| Token | Size | Line height | Usage |
|---|---|---|---|
| `text-3xl` | 30px | 36px | Dashboard page titles, dev portal H1 |
| `text-2xl` | 24px | 32px | Section headers |
| `text-xl` | 20px | 28px | Card titles, subsection |
| `text-lg` | 18px | 28px | Lead paragraphs, callouts |
| `text-base` | 16px | 24px | Default body |
| `text-sm` | 14px | 20px | Table body, form labels |
| `text-xs` | 12px | 16px | Metadata, badges, timestamps |
| `text-2xs` | 11px | 14px | Dense operator tables only (use sparingly) |

### Font weight usage
- 400 — body copy, table rows
- 500 — UI labels, nav, button text, data emphasis
- 600 — headings, active nav, key metrics
- 700 — reserved for page titles and high-emphasis numbers only

## Color

Cool slate neutrals, single teal accent, muted semantic palette.

### Neutrals
| Token | Light | Dark | Usage |
|---|---|---|---|
| `paper` | `#F8FAFC` | `#0B1220` | Outermost background |
| `surface` | `#FFFFFF` | `#131A2B` | Cards, panels, primary content containers |
| `subtle` | `#F1F5F9` | `#1F2937` | Subtle backgrounds, zebra-striped rows, hover states |
| `border` | `#E2E8F0` | `#2A3242` | Dividers, input borders, table lines |
| `ink-muted` | `#64748B` | `#94A3B8` | Secondary text, metadata |
| `ink` | `#0F172A` | `#E5E7EB` | Primary text |

### Accent
- `accent` `#146B6B` (deep teal) — primary actions, selected rows, active filters, links in dashboard UI.
- `accent-hover` `#0F5858` — hover state for accent elements.
- `accent-pressed` `#0A4545` — active/pressed.
- `accent-subtle` `#E6F2F2` (light) / `#0B2929` (dark) — filled backgrounds for selected states.

**Accent is used sparingly.** If every third element on a page is teal, the accent has failed. Rule of thumb: at most one visible accent element per viewport region.

### Semantic
| Token | Hex | Usage |
|---|---|---|
| `success` | `#2E7D4F` | Applied intents, healthy DPUs, passing attestation |
| `warning` | `#C98A2B` | Drift detected, degraded state, stale status |
| `error` | `#B3261E` | Failed intents, unreachable agents, invalid signature |
| `info` | `#4A6B8A` | Informational banners, pending states |

Semantic colors have corresponding `-subtle` backgrounds (10% saturation) for alert panels: `success-subtle` `#E8F3EC`, `warning-subtle` `#FAF1DF`, `error-subtle` `#F7E3E1`, `info-subtle` `#E7EEF5` (light mode).

### Data visualization (categorical)
8-color palette, colorblind-safe (IBM Design safe palette), deliberately excludes the accent so charts don't fight CTAs:
`#648FFF` `#785EF0` `#DC267F` `#FE6100` `#FFB000` `#009E73` `#56B4E9` `#8A6F3B`

For sequential data (heatmaps, intensity): single-hue teal scale derived from `accent`, 7 stops.

### Dark mode strategy
- Reduce saturation of semantic colors by 10-15%.
- `accent` holds; `accent-subtle` flips to dark-teal background (`#0B2929`).
- Never invert the accent hue.

## Spacing

4px base unit. All spacing snaps to this grid.

| Token | px | Usage |
|---|---|---|
| `space-2xs` | 2 | Icon-to-text in tight UI |
| `space-xs` | 4 | Badge padding, dense table cell |
| `space-sm` | 8 | Form input padding, button padding y |
| `space-md` | 16 | Card padding, section internal gap |
| `space-lg` | 24 | Card-to-card, section gap |
| `space-xl` | 32 | Page section boundaries (dashboard) |
| `space-2xl` | 48 | Page section boundaries (dev portal) |
| `space-3xl` | 64 | Dev portal top-of-article spacing |

### Density per surface
- **(A) Operator dashboard:** compact. Use `space-xs`/`space-sm` for table cells; `space-md`/`space-lg` for card grids. An SRE reviewing 400 DPUs shouldn't need to scroll past 20.
- **(C) Developer portal:** spacious. Use `space-lg`/`space-xl` for reading rhythm; `space-2xl`/`space-3xl` for article top/bottom.

## Layout

### Operator dashboard (A)
- Grid-disciplined. Sidebar (240px fixed) + top bar (56px) + content.
- Content grid: 12-column, 16px gutters, max-width 1600px, edges align to a consistent outer margin.
- Table-first UI. Tables support: column sort, column filter, column show/hide, saved views, row density toggle (comfortable / compact / dense).
- Card grids for fleet summary widgets: minimum card width 280px, auto-fill.

### Developer portal (C)
- Hybrid layout.
- API reference pages: three-pane (nav / content / live request-response example), max content width 900px for prose, 1200px for pages with code-right layout.
- Guides and tutorials: single-column editorial, max content width 720px, line length ~72 characters.
- Strict max widths on code blocks: never full-bleed; cap at 880px with horizontal scroll inside.

### Border radius
**4px everywhere.** Single value; no hierarchical radius scale. Pills (status badges, tag chips): `999px`. Avatars: circular.

## Motion

Minimal-functional only.

| Token | Duration | Easing | Usage |
|---|---|---|---|
| `motion-instant` | 50ms | linear | Focus rings, tooltips appearing |
| `motion-quick` | 120ms | ease-out | Hover, button press feedback |
| `motion-standard` | 180ms | ease-out | Panel open/close, accordion |
| `motion-emphasis` | 240ms | cubic-bezier(0.2, 0.8, 0.2, 1) | Modal appear, toast enter |

**No scroll-driven animation. No entrance choreography on page load. No parallax.** Users at 3am don't want motion unless it carries information.

Reduced-motion users (`prefers-reduced-motion: reduce`): all transitions collapse to `1ms`. Focus and hover states remain but jump instantly.

## Icons

- **Library:** Lucide (MIT, well-maintained, comprehensive).
- **Stroke width:** 1.5px default, 2px for sizes 16px and below.
- **Sizes:** 16px, 20px, 24px. Never scale arbitrarily.
- **Color:** inherits `currentColor`; accent color only when icon is the interaction target (not as decoration).

## Component Inventory (v1)

Minimum set the DESIGN.md locks in:

**Controls:** Button (primary/secondary/ghost/danger), Input (text/number/password), Select, Combobox, Checkbox, Radio, Toggle, Slider, Date/Time picker.

**Data display:** Table (sortable/filterable/paginated), Card, Stat (label + value + delta), Badge, Tag/Chip, Avatar, Tooltip, Progress bar, Spinner.

**Feedback:** Alert (success/warning/error/info), Toast, Banner, Dialog/Modal, Empty state, Error state.

**Navigation:** Sidebar nav, Top bar, Breadcrumb, Tabs, Pagination.

**Domain-specific (operator dashboard):** DPU card (status + vendor badge + capability summary), Intent row (phase + tenant + bound DPU + drift indicator), Attestation event timeline, Capability matrix grid.

**Dev portal:** Code block with language tag and copy button, API endpoint card (method + path + params), Parameter table, Response tabs (schema / example), Callout (note / warning / deprecated / beta).

## Empty, Loading, Error States

Every component must define all four states. Empty states include a one-sentence explanation and, where relevant, a primary action. Loading states are skeletons, not spinners, for content areas; spinners only for short inline operations (<1s). Error states show the error and a recovery action.

## Accessibility

- All interactive elements: keyboard-reachable, visible focus ring (2px accent outline, 2px offset), `aria-*` labeled.
- Color contrast: WCAG AA minimum (4.5:1 for body text, 3:1 for large text and non-text). AAA where feasible.
- No color-only information. Status uses icon + color + text label.
- Reduced motion and high contrast honored.
- Target size: minimum 40×40px for touch, 24×24px for pointer-only desktop.

## Dark Mode

First-class. Not an afterthought. Every component ships with both modes from day one. Default follows `prefers-color-scheme`; user override stored per-account.

Operator dashboard defaults to **dark** (ops users overwhelmingly prefer dark for long sessions). Dev portal defaults to **light** (reading).

## Writing & Voice (UI copy)

- Direct, technical, calm. No exclamation points in dashboard UI.
- Error messages name what happened and what to try. Never "Something went wrong." Always "Intent rejected: signature failed verification against active signing keys."
- Use domain terms consistently: **intent**, **IR object**, **DPU**, **bound**, **drift**, **stale**, **capability**, **SKU**. Do not invent synonyms in UI.
- Avoid anthropomorphism. The system doesn't "think" or "believe"; it "detected," "rejected," "applied."

## Decisions Log

| Date | Decision | Rationale |
|---|---|---|
| 2026-04-15 | Initial design system created | Scoped to operator dashboard (A) and developer portal (C); tenant console (B) conforms to host cloud. |
| 2026-04-15 | Geist family across all surfaces | Infra-tool category standard; built for UI density; legible at small sizes. |
| 2026-04-15 | Cool slate neutrals over warm neutrals | Industry standard; safer dark mode; avoids premium-brand signaling inappropriate for infrastructure tooling. |
| 2026-04-15 | Deep teal `#146B6B` accent | Distinctive in an infra category dominated by blue/purple, without contrarianism. |
| 2026-04-15 | 4px border radius everywhere | Signals "precision instrument" without being brutalist. |
| 2026-04-15 | No entrance/scroll motion | Control-plane software for on-call users; motion must carry information. |

## Read Before UI Work

Any code that produces visual output for surfaces A or C must read this document first. Color values, typography, spacing, and motion are not negotiable without updating this file. In code review and QA, flag any deviation.
