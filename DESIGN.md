# Design System — DPU Offload Platform

**Revision:** R2 (2026-04-15, post plan-design-review)

## Contents
1. [Product Context](#product-context)
2. [Surfaces in Scope](#surfaces-in-scope)
3. [Token Implementation](#token-implementation)
4. [Aesthetic Direction](#aesthetic-direction)
5. [Typography](#typography)
6. [Color](#color)
7. [Spacing](#spacing)
8. [Layout](#layout)
9. [Breakpoints & Responsive](#breakpoints--responsive)
10. [Motion](#motion)
11. [Icons](#icons)
12. [Elevation](#elevation)
13. [Component Inventory](#component-inventory-v1)
14. [Empty, Loading, Error States](#empty-loading-error-states)
15. [Domain State Mapping](#domain-state-mapping)
16. [Accessibility](#accessibility)
17. [Dark Mode](#dark-mode)
18. [Writing & Voice](#writing--voice-ui-copy)
19. [Storybook & Component Catalog](#storybook--component-catalog)
20. [Decisions Log](#decisions-log)
21. [Read Before UI Work](#read-before-ui-work)

## Product Context
- **What this is:** Public cloud DPU offload orchestration platform. Tenants declare networking, security, RDMA, and storage intent; the platform realizes it on BlueField, Intel IPU, and Xsight DPUs.
- **Who it's for:** Platform SREs and cloud ops engineers (operator dashboard); cloud tenants (console integration); senior infrastructure developers consuming the API (developer portal).
- **Use register:** Calm, precise, load-bearing. This runs customer networks; the UI should respect that. Built to be legible at 3am for on-call users.
- **Reference peers:** Datadog, Grafana, Cloudflare dashboard, Stripe dashboard, Tailscale admin, Temporal Console, Fly.io docs.

### User journeys we design for
- **Operator dashboard journey:** 3am page, eyes barely open, needs to find the one broken DPU in a fleet of thousands in under 30 seconds. Density wins; decoration is friction.
- **Developer portal journey:** daytime, reading to learn, copy-pasting curl commands and YAML snippets. Must work on the first paste. Stable deep links to error codes. Code blocks don't wrap or break on copy.

## Surfaces in Scope
- **(A) Operator fleet dashboard** — platform ops view of DPU fleet health, intent status, drift alerts, attestation events.
- **(C) Developer portal / docs** — API reference, SKU catalog docs, runbooks, tutorials.

## Surface NOT in Scope
- **(B) Tenant cloud-console view** — conforms to the host cloud's existing design system (AWS, GCP, Azure, or proprietary cloud console). Do not invent visual identity for B. Where cloud-console integration requires representing DPU-platform concepts, inherit host conventions and reference this document only for terminology and data formats, not visual treatment.

## Token Implementation

**Source of truth:** a single file `packages/ui-tokens/tokens.css` defines all tokens as CSS custom properties on `:root` and `[data-theme="dark"]`.

**Consumption:**
- Apps use CSS custom properties directly: `color: var(--ink);`
- Tailwind consumers use `packages/ui-tokens/tailwind.preset.ts`, which imports from `tokens.css` via PostCSS. No Tailwind-only constants are allowed.
- For non-CSS environments (native, email), a generated `tokens.json` is emitted by a build step from the same source.

**Rule:** nothing hardcodes hex values, px values, or font names in application code. Any deviation gets caught in CI (`grep` for literal `#[0-9a-f]{3,6}` outside `packages/ui-tokens/`).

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
| `text-2xs` | 11px | 14px | Dense operator tables only; pair with `ink` never `ink-muted` |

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
| `border` | `#E2E8F0` | `#2A3242` | Decorative dividers and table row lines (≥1px). **NOT for form-input borders.** |
| `border-strong` | `#94A3B8` | `#475569` | Form input borders, any non-text UI requiring ≥3:1 contrast per WCAG |
| `ink-muted` | `#64748B` | `#94A3B8` | Secondary text, metadata. Contrast on `surface` = 4.54:1 — at WCAG AA floor. Do not use with weight <400 or size <14px. |
| `ink` | `#0F172A` | `#E5E7EB` | Primary text |

### Accent (light/dark split — required for WCAG AA)
| Token | Light | Dark | Usage |
|---|---|---|---|
| `accent` | `#146B6B` | `#2CA5A5` | Primary actions, selected rows, active filters, body links |
| `accent-hover` | `#0F5858` | `#3BBFBF` | Hover on accent elements |
| `accent-pressed` | `#0A4545` | `#4FD4D4` | Active / pressed |
| `accent-subtle` | `#E6F2F2` | `#0B2929` | Filled backgrounds for selected states |
| `accent-focus-ring` | `#146B6B` | `#2CA5A5` | 2px focus outline, 2px offset. Matches `accent` per mode. |

**Accent is used sparingly.** If every third element on a page is teal, the accent has failed. Rule of thumb: at most one visible accent element per viewport region.

### Semantic
| Token | Hex | Text use? | Icon/border use? | Usage |
|---|---|---|---|---|
| `success` | `#2E7D4F` | ✓ AA | ✓ | Applied intents, healthy DPUs, passing attestation |
| `warning` | `#C98A2B` | **✗ 3.2:1** | ✓ | **Not for body text.** Icons, borders, and pill backgrounds only. Text inside a warning pill uses `ink` on `warning-subtle`. |
| `error` | `#B3261E` | ✓ AA | ✓ | Failed intents, unreachable agents, invalid signature |
| `info` | `#4A6B8A` | ✓ AA | ✓ | Informational banners, pending states |

Each has an `-subtle` background for alert panels: `success-subtle` `#E8F3EC`, `warning-subtle` `#FAF1DF`, `error-subtle` `#F7E3E1`, `info-subtle` `#E7EEF5` (light mode; dark mode reduces saturation 10-15%).

### Data visualization (categorical)
8-color palette, colorblind-safe (Wong/Okabe-Ito palette, the community-standard qualitative palette for protanopia/deuteranopia/tritanopia). Deliberately excludes the accent so charts don't fight CTAs:
`#648FFF` `#785EF0` `#DC267F` `#FE6100` `#FFB000` `#009E73` `#56B4E9` `#8A6F3B`

For sequential data (heatmaps, intensity): single-hue teal scale derived from `accent`, 7 stops.

### Dark mode strategy
- Reduce saturation of semantic colors by 10-15%.
- `accent` shifts luminance (not hue) for dark mode. See table above.
- Focus rings use the mode-specific accent; never fall back to the light-mode value on a dark surface.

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

## Breakpoints & Responsive

| Token | min-width | Applies to |
|---|---|---|
| `bp-sm` | 640px | Inline utilities; dev portal mobile reading |
| `bp-md` | 768px | Dev portal navigation collapses to top drawer |
| `bp-lg` | 1024px | Operator dashboard sidebar collapses to 56px icon rail |
| `bp-xl` | 1280px | Operator dashboard at full fidelity (target viewport) |
| `bp-2xl` | 1536px | Comfortable column counts for 4k+ monitors |

### Operator dashboard responsive policy
- **≥1280px:** full fidelity (sidebar + topbar + content).
- **1024-1279px:** sidebar collapses to icon rail; hover reveals labels.
- **<1024px:** **not supported.** Ship an "Open on desktop" banner with a "mail yourself a link" action. Ops dashboards on phones are hostile to the 3am user; pretending otherwise ships a worse product.

### Developer portal responsive policy
- **≥1024px:** three-pane (nav / content / live example).
- **768-1023px:** two-pane (nav collapses to hamburger; content + live example stack).
- **<768px:** single-column; nav in top drawer; live examples collapse to a "Run this" button that expands to full width.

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

- **Library:** Lucide, pinned to `lucide-react@0.445.x` (minor versions within 0.445 allowed; major version bumps require design review — Lucide has historically changed icon shapes across majors).
- **Stroke width:** 1.5px default, 2px for sizes 16px and below.
- **Sizes:** 16px, 20px, 24px. Never scale arbitrarily.
- **Color:** inherits `currentColor`; accent color only when icon is the interaction target (not as decoration).

## Elevation

**No shadows.** Elevation is expressed by changes in surface color and border.

| Level | Background | Border |
|---|---|---|
| 0 (page) | `paper` | none |
| 1 (card / panel) | `surface` | 1px `border` |
| 2 (popover / dropdown) | `surface` | 1px `border-strong` + 8px inset offset from trigger |
| 3 (modal / dialog) | `surface` | 1px `border-strong`, blocking backdrop = `ink` at 40% alpha |

No `box-shadow` tokens. If a designer feels they need a shadow, the answer is stronger border or better spacing.

## Component Inventory (v1)

Minimum set the DESIGN.md locks in.

**Controls:** Button (primary/secondary/ghost/danger), Input (text/number/password), Select, Combobox, Checkbox, Radio, Toggle, Slider, Date/Time picker.

**Data display:** Table (sortable/filterable/paginated), Card, Stat (label + value + delta), Badge, Tag/Chip, Avatar, Tooltip, Progress bar, Spinner.

**Feedback:** Alert (in-content, persistent, for critical information), Banner (page-level, dismissible, for status), Toast (transient, ≤5s, for non-blocking confirmations), Dialog/Modal (blocking, for decisions), Empty state, Error state.

**Navigation:** Sidebar nav, Top bar, Breadcrumb, Tabs, Pagination.

**Domain-specific (operator dashboard):** DPU card (status + vendor badge + capability summary), Intent row (phase + tenant + bound DPU + drift indicator), Attestation event timeline, Capability matrix grid.

**Dev portal:** Code block with language tag and copy button, API endpoint card (method + path + params), Parameter table, Response tabs (schema / example), Callout (note / warning / deprecated / beta).

### Card discipline
**Cards only when the card IS the interaction target or contains a meaningful grouping of live data with its own state.** Never used as decoration or to create symmetric N-column grids. If a section would be a 3-column card grid of static content, it's a list or a table instead.

## Empty, Loading, Error States

Every component must define all four states. Empty states include a one-sentence explanation and, where relevant, a primary action. Loading states are skeletons (shaped-placeholder rectangles at exact dimensions of the real content) for content areas; spinners only for short inline operations (<1s). Error states show the error and a recovery action.

### Required skeletons for domain components
- **DPU card skeleton:** 280px × 120px rectangle. Four stacked `subtle` bars: title 60%, meta 40%, meta 30%, meta 50%. Animation: 1.5s opacity pulse 0.4→0.8, respects `prefers-reduced-motion`.
- **Intent row skeleton:** full-width row, same height as real row (52px compact / 60px comfortable). Four inline `subtle` segments sized to match real columns.
- **Capability matrix cell skeleton:** matches cell dimensions; single `subtle` fill; no pulse (grid of pulsing cells looks broken).

### Required empty states
- **"No DPUs in this shard":** title "No DPUs attested yet", body "Attested DPUs appear here as they complete enrollment. Enrollment usually takes under 2 minutes after a DPU boots.", primary action "Open provisioning runbook".
- **"No intents matching filter":** title "No matches", body "Try clearing the tenant filter or the phase filter.", primary action "Clear filters".
- **"No attestation events in last 24h":** title "No attestation events", body "Quiet is good. Events appear here in real time.", no primary action.

## Domain State Mapping

Domain-specific IR object states map to the semantic color system. Use these mappings consistently; do not invent new colors for states.

| Domain state | Semantic token | Visual treatment |
|---|---|---|
| `Pending` | `info` | `info-subtle` badge background, `ink` text |
| `Scheduled` | `info` | same |
| `Applied` | `success` | `success-subtle` badge, small checkmark icon |
| `Degraded` | `warning` | `warning-subtle` badge, warning icon |
| `Failed` | `error` | `error-subtle` badge, error icon |
| `Stale` | `ink-muted` | badge with no fill, italic meta text, clock icon |
| `Unschedulable` | `error` | `error-subtle` + tooltip with reason |
| `Drift detected` | `warning` | inline `warning` dot (6px) + "drift" label, clicking reveals diff |
| `Signature invalid` | `error` | `error` icon + text "Signature invalid" — always show, never silent |

## Accessibility

- All interactive elements: keyboard-reachable, visible focus ring (`accent-focus-ring` per mode, 2px outline, 2px offset).
- Color contrast: WCAG AA minimum (4.5:1 body text, 3:1 large text and non-text UI). AAA where feasible. Known tight pairs (`ink-muted` on `surface`) documented in the Color section.
- No color-only information. Status uses icon + color + text label.
- Reduced motion and forced-colors (`prefers-contrast: more`, `forced-colors: active`) honored.
- **Target sizing:** minimum 40×40px for touch; 24×24px for pointer-only desktop; **minimum 8px clear space between adjacent independent interactive targets** (WCAG target-spacing guidance).
- Screen-reader: domain badges announce both the visual status and the semantic meaning ("Drift detected, warning").

## Dark Mode

First-class. Not an afterthought. Every component ships with both modes from day one. Default follows `prefers-color-scheme`; user override stored per-account.

Operator dashboard defaults to **dark** (ops users overwhelmingly prefer dark for long sessions). Dev portal defaults to **light** (reading).

Dark-mode accent is `#2CA5A5` — not the light-mode `#146B6B`. Using light-mode accent on dark surface fails WCAG AA (measured 1.9:1). Always use the mode-specific variant.

## Writing & Voice (UI copy)

Applies to all surfaces (dashboard and dev portal).

- Direct, technical, calm. No exclamation points anywhere.
- Error messages name what happened and what to try. Never "Something went wrong." Examples by failure class:
  - **Admission rejection:** "Intent rejected: signature failed verification against active signing keys. The IR Signer may be in key-rotation overlap — retry in 30 seconds. If it persists, contact the platform operator."
  - **Scheduler inability:** "Unschedulable: no DPU in shard `us-east-1-shard-2` satisfies capabilities [`vxlan`, `ipsec-aes-gcm-256`]. Request a capability upgrade or change region."
  - **Agent unreachable:** "DPU `dpu-rack7-slot3` has not reported in 4 minutes. Dataplane is still forwarding from the local cache. The control plane will mark the intent `Stale` at 5 minutes."
  - **Key rotation pending:** "Signature uses key `dev-key-1`, which is deprecated. New signatures must use `dev-key-2`. Existing state is unaffected."
  - **Tenant-isolation missing:** "This DPU does not declare `tenant-isolation` in its capability manifest. Tenant workloads will not be scheduled here. Contact the platform operator."
- Use domain terms consistently: **intent**, **IR object**, **DPU**, **bound**, **drift**, **stale**, **capability**, **SKU**, **shard**, **attested**, **signed**. Do not invent synonyms.
- Avoid anthropomorphism. The system doesn't "think" or "believe"; it "detected," "rejected," "applied."
- For dev portal: code examples must be copy-paste-runnable as shown. No placeholder `<your-id>` tokens without a "how to get yours" link.

## Storybook & Component Catalog

- **Location:** `packages/ui-storybook/` at the monorepo root.
- **Purpose:** single render surface for all components in both modes, all states. Every component in the Component Inventory has at minimum: default, hover, focus, disabled, loading, empty, error stories.
- **CI gate:** a PR that changes a component without updating its story fails CI. Visual regression via `@storybook/test-runner` + Chromatic (or equivalent).
- **Design review:** `/design-review` runs against the deployed Storybook URL, not production.

## Decisions Log

| Date | Decision | Rationale |
|---|---|---|
| 2026-04-15 | Initial design system created | Scoped to operator dashboard (A) and developer portal (C); tenant console (B) conforms to host cloud. |
| 2026-04-15 | Geist family across all surfaces | Infra-tool category standard; built for UI density; legible at small sizes. |
| 2026-04-15 | Cool slate neutrals over warm neutrals | Industry standard; safer dark mode; avoids premium-brand signaling inappropriate for infrastructure tooling. |
| 2026-04-15 | Deep teal `#146B6B` accent (light) | Distinctive in an infra category dominated by blue/purple, without contrarianism. |
| 2026-04-15 | 4px border radius everywhere | Signals "precision instrument" without being brutalist. |
| 2026-04-15 | No entrance/scroll motion | Control-plane software for on-call users; motion must carry information. |
| 2026-04-15 (R2) | Dark-mode accent `#2CA5A5` | Light-mode accent `#146B6B` on dark surface fails WCAG AA (1.9:1). Luminance-shifted variant measures 6.2:1. |
| 2026-04-15 (R2) | `border-strong` added | Default `border` `#E2E8F0` fails WCAG 3:1 non-text contrast against `surface`. Form inputs require `border-strong`. |
| 2026-04-15 (R2) | `warning` marked text-unsafe | `#C98A2B` measures 3.2:1 on white; below AA body text. Reserved for icons, borders, pill fills. |
| 2026-04-15 (R2) | Data-vis attribution corrected | Palette is Wong/Okabe-Ito, not IBM Design. |
| 2026-04-15 (R2) | No shadows; elevation via border + surface shift | Consistent with instrument-grade aesthetic. |
| 2026-04-15 (R2) | Operator dashboard not supported below 1024px | Ops dashboards on phones are hostile; explicit "open on desktop" banner. |
| 2026-04-15 (R2) | Domain state → semantic token mapping locked | Prevents drift/stale/unschedulable from shipping with inconsistent treatment. |
| 2026-04-15 (R2) | Storybook + CI gate mandatory | Without a catalog, components drift within weeks. |

## Read Before UI Work

Any code that produces visual output for surfaces A or C must read this document first. Color values, typography, spacing, and motion are not negotiable without updating this file and its Decisions Log. In code review and QA, flag any deviation.
