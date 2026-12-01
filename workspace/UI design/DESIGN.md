---
name: HarmoTrek UI
colors:
  brand-blue: '#1fabec'
  brand-orange: '#f5622e'
  surface: '#f8fafc'
  surface-dim: '#e2e8f0'
  surface-bright: '#f8fafc'
  surface-container-lowest: '#ffffff'
  surface-container-low: '#f1f5f9'
  surface-container: '#eef2f6'
  surface-container-high: '#e2e8f0'
  surface-container-highest: '#cbd5e1'
  on-surface: '#0f172a'
  on-surface-variant: '#475569'
  inverse-surface: '#0f172a'
  inverse-on-surface: '#f1f5f9'
  outline: '#94a3b8'
  outline-variant: '#e2e8f0'
  surface-tint: '#0b72b9'
  primary: '#0b72b9'
  on-primary: '#ffffff'
  primary-container: '#d9f0fc'
  on-primary-container: '#075689'
  inverse-primary: '#7ccff5'
  secondary: '#ee5a24'
  on-secondary: '#ffffff'
  secondary-container: '#ffe8dc'
  on-secondary-container: '#c2410c'
  tertiary: '#35618d'
  on-tertiary: '#ffffff'
  tertiary-container: '#77a2d2'
  on-tertiary-container: '#003860'
  error: '#d92d20'
  on-error: '#ffffff'
  error-container: '#fef3f2'
  on-error-container: '#b42318'
  primary-fixed: '#d9f0fc'
  primary-fixed-dim: '#7ccff5'
  on-primary-fixed: '#0b3d63'
  on-primary-fixed-variant: '#075689'
  secondary-fixed: '#ffe8dc'
  secondary-fixed-dim: '#fdba9a'
  on-secondary-fixed: '#7c2d12'
  on-secondary-fixed-variant: '#c2410c'
  tertiary-fixed: '#d0e4ff'
  tertiary-fixed-dim: '#9fcafc'
  on-tertiary-fixed: '#001d35'
  on-tertiary-fixed-variant: '#174974'
  background: '#f8fafc'
  on-background: '#0f172a'
  surface-variant: '#f1f5f9'
typography:
  display:
    fontFamily: Inter
    fontSize: 48px
    fontWeight: '700'
    lineHeight: 56px
    letterSpacing: -0.03em
  display-mobile:
    fontFamily: Inter
    fontSize: 32px
    fontWeight: '700'
    lineHeight: 40px
    letterSpacing: -0.02em
  headline-lg:
    fontFamily: Inter
    fontSize: 32px
    fontWeight: '700'
    lineHeight: 40px
    letterSpacing: -0.02em
  headline-lg-mobile:
    fontFamily: Inter
    fontSize: 24px
    fontWeight: '700'
    lineHeight: 32px
    letterSpacing: -0.01em
  headline-md:
    fontFamily: Inter
    fontSize: 22px
    fontWeight: '600'
    lineHeight: 28px
    letterSpacing: -0.01em
  headline-sm:
    fontFamily: Inter
    fontSize: 18px
    fontWeight: '600'
    lineHeight: 24px
  body-lg:
    fontFamily: Inter
    fontSize: 16px
    fontWeight: '400'
    lineHeight: 26px
  body-md:
    fontFamily: Inter
    fontSize: 14px
    fontWeight: '400'
    lineHeight: 22px
  body-sm:
    fontFamily: Inter
    fontSize: 12px
    fontWeight: '400'
    lineHeight: 18px
  label-lg:
    fontFamily: Inter
    fontSize: 14px
    fontWeight: '600'
    lineHeight: 18px
    letterSpacing: 0.02em
  label-md:
    fontFamily: Inter
    fontSize: 12px
    fontWeight: '600'
    lineHeight: 16px
    letterSpacing: 0.04em
  label-sm:
    fontFamily: Inter
    fontSize: 11px
    fontWeight: '700'
    lineHeight: 14px
    letterSpacing: 0.05em
rounded:
  sm: 0.125rem
  DEFAULT: 0.25rem
  md: 0.375rem
  lg: 0.5rem
  xl: 0.75rem
  full: 9999px
spacing:
  space-2xs: 0.25rem
  space-xs: 0.5rem
  space-sm: 0.75rem
  space-md: 1rem
  space-lg: 1.5rem
  space-xl: 2rem
  space-2xl: 3rem
  space-3xl: 4rem
  gutter-mobile: 1rem
  gutter-desktop: 1.5rem
  container-max: 1200px
---

## Brand & Style

The design system establishes a high-clarity, precision-engineered interface for AI-assisted personalized group travel planning. It resolves the complex, high-friction friction points of collaborative travel coordination—conflicting schedules, fragmented budgets, and itinerary consensus—through rigorous structural balance and energetic forward momentum.

The design philosophy combines **Technical Modernism** with crisp travel utility:
- **Structure Meets Kinetic Energy:** Solid structural framework representing logistical constraints and group harmony, paired with punchy kinetic accents that mark decision paths, action items, and optimized travel routes.
- **Zero-Gradient Pure Flatness:** Absolute elimination of color blends, blurred overlays, or iridescent fades. Color is functional, categorical, and deliberately graphic. Depth is achieved via precise boundaries, flat surfaces, solid badge tokens, and disciplined typographic scale.
- **Cognitive Clarity & Speed:** Group members scanning itineraries require zero visual ambiguity. Visual weight is immediate, contrast meets strict accessibility thresholds, and every node on an itinerary is treated with crisp architectural logic.

## Colors

The palette is taken directly from the logo (`logo_harmotrek.png`): a structural blue and a kinetic orange on cool slate neutrals. Proportion guide: ~70% neutral canvas, ~20% ink, ~8% blue, ~2% orange.

- **HarmoBlue (logo `#1FABEC`):** Brand fill — logo, map routes and waypoints, active dots, focus ring, selected tints (`#D9F0FC`, `#F0F9FF`). Never used as a background behind white text (2.6:1).
- **HarmoBlue Action (`#0B72B9`, hover/dark `#075689`):** Primary buttons, links, active tabs, positive amounts. 5.1:1 against white.
- **HarmoOrange (logo `#F5622E`, button fill `#EE5A24`, text `#C2410C`, tint `#FFE8DC`):** One kinetic CTA per screen — "Chốt & Bắt đầu Chuyến đi", VietQR settle-up — plus negative balances and urgency.
- **Ink Navy (`#0F172A`):** Headings, body text, dark navigation and footers. Secondary text `#475569`, tertiary `#334155`/`#64748B`.
- **Canvas (`#F8FAFC`, `#F1F5F9`, `#FFFFFF`):** Cool off-white app canvas, segmented-control and chip wells, white cards. Borders `#E2E8F0`, input borders `#CBD5E1`.
- **Semantic (unchanged from brand):** Amber (`#F59E0B` / text `#B45309` / tint `#FEF3C7`) for leader, budget and pending states; Red (`#D92D20` / text `#B42318` / tint `#FEF3F2`) for errors only; Violet (`#6D28D9` / tint `#F5F3FF`) only for "Chỉ mình bạn thấy" private content.
- **Photo scrims:** navy `rgba(8,18,38,α)`, never brand-tinted overlays.

### Functional Roles & Rule
Gradients are strictly prohibited across all surfaces, fills, borders, text masks, and button states. Hover and interactive states transition exclusively between defined flat hex values.

## Typography

A single family, **Inter** (variable, 400–800, with the Vietnamese subset), for every surface: headlines, UI, body and numbers. Hierarchy comes from size and weight only — no serif display face, no script/handwritten face.
- **Display / H1 / H2:** 700–800, letter-spacing −0.03em (−0.035em at 60px).
- **H3 & labels:** 600, normal tracking.
- **Body:** 400, 15–16px, line-height 1.6.
- **Notes on photos** (former handwritten notes): 600, no rotation.
- Enable `font-feature-settings: 'cv11', 'ss03'` (single-storey a, rounded quotes) and `-webkit-font-smoothing: antialiased`.

Tabular figures (`tnum`) must be enforced on all numeric values including pricing, departure dates, seat counts, and voting split scores to avoid layout jitter during real-time collaborative updates.

## Layout & Spacing

The layout is built on a 4px/8px modular baseline to support dense travel schedules alongside generous collaborative cards.

### Grid Framework
- **Mobile (< 768px):** Single-column stacked flow with a rigid `16px` outer margin. Dynamic itinerary elements lock to full-width card drawers and horizontally scrollable timeline strips.
- **Tablet (768px - 1024px):** 8-column layout with `24px` gutters. Map and contextual schedule split 50/50.
- **Desktop (1024px+):** 12-column layout pinned to a `1200px` max container. Core architecture adopts a persistent asymmetric split: a 4-column constraint & preference filter/consensus column alongside an 8-column day-by-day interactive itinerary rail.

Internal padding follows a strict 8px increment rule. Group avatars, timeline markers, and cost badges align on fixed geometric coordinates to mimic topological transit maps.

## Elevation & Depth

To preserve the strict flat travel-tech mandate, this design system repudiates drop shadows, ambient blurs, and skeuomorphic embossing.

Depth is constructed entirely via **Layered Solid Planar Geometry**:
- **Level 0 (App Canvas):** Pure solid `#F8FAFC` background.
- **Level 1 (Card & Module Surfaces):** Solid `#FFFFFF` fill bounded by a crisp 1.5px solid `#E2E8F0` or `#0F172A` outline.
- **Level 2 (Active/Selected States):** Solid `#FFFFFF` with a 2px high-contrast `#1FABEC` or `#F5622E` perimeter border. Hover displacement shifts the target 2px up and 2px left with a solid `2px 2px 0px #0F172A` flat hard-edge shadow (no blur).
- **Level 3 (Modals & Overlays):** Solid `#FFFFFF` modals framed with a bold 2px `#0F172A` border set over a 40% solid `#0F172A` flat dimming backdrop (no backdrop blur).

### Update 2026-11-26: vibrancy and motion (overrides the flat rules above where they conflict)

The strictly flat, all-white surfaces read as pale in the built product. From now on:

- **Soft shadows instead of hard ink borders.** Cards use `--shadow-card` (hover `--shadow-card-hover`), panels and floating elements `--shadow-panel`. Hard `2px 2px 0` shadows and 1.5px ink outlines are retired.
- **One bold band per page.** The top of a main page is a full-width hero: the relevant trip photo with a navy scrim (left darker), or, without a photo, a brand radial gradient `#1FABEC → #0B72B9 → #0B2A44`. Big numbers (countdown, day x/y) and the page's primary action live there.
- **Glass on photos.** Cards placed on a hero use white at 12% with `backdrop-blur-md` and a 20% white border; text is white.
- **Tinted bands between sections.** Alternate white/canvas with a light brand band (`#EAF5FC → #F8FAFC`) so long pages have rhythm.
- **State colour on trip cards.** Đang diễn ra = kinetic `#EE5A24` (with a pulsing dot), Đang lên kế hoạch = HarmoBlue, Chưa bắt đầu = teal `#0F766E`, Đã kết thúc = slate. Kinetic is still the only colour for the single primary action.
- **Photos bigger.** Trip and destination cards lead with large photos (16:10 or 3:4), titles on photos use a navy bottom scrim.
- **Wider container on main pages.** 1320px instead of 1200px.
- **Motion** (CSS only, all in `globals.css`; automatically off when the OS asks for reduced motion):
  - `animate-rise-in`: hero content and cards slide up and fade in; `Reveal` staggers grids on scroll.
  - `hover-lift` + `lift-zoom`: cards lift 4px with a stronger shadow; their photo scales to 1.07.
  - `animate-ken-burns`: slow 22s zoom/pan on hero photos.
  - `animate-live-ping`: expanding ring on "live" dots (trip in progress, next task).
  - `animate-grow-x`: progress bars fill from 0.
  - `useCountUp`: big numbers count up on first render.

## Shapes

The design system maintains a structured, purposeful corner radius:
- Base components (cards, text fields, tables) apply a compact `4px` (`0.25rem`) border radius, reinforcing architectural stability and precision.
- Modals, large route cards, and major itinerary pods scale up to `8px` (`0.5rem`).
- Avatars, route sequence checkpoints, status pips, and counter dots remain strict circles (`50%` / full round) to visually echo travel waypoints and graph nodes.

## Components

### Buttons
- **Primary Kinetic (HarmoOrange):** Background `#EE5A24`, text `#FFFFFF`, border `1.5px solid #0F172A`. On hover, background shifts to `#CC4413` with a flat 2px offset.
- **Secondary Structural (HarmoBlue):** Background `#0B72B9`, text `#FFFFFF`, border `1.5px solid #0F172A`. Used for group coordination actions (e.g., "Add Poll", "Sync Calendar").
- **Tertiary Utility:** Background `#FFFFFF`, text `#0F172A`, border `1.5px solid #CBD5E1`.
- **Destructive:** Background `#EF4444`, text `#FFFFFF`, border `1.5px solid #0F172A`.

### Chips & Badges
- **Constraint / Filter Chip:** Solid `#F1F5F9` background, `#1E4E79` text, `1px solid #CBD5E1` border. Selected state swaps to solid `#0B72B9` background with `#FFFFFF` text.
- **Route / Status Badge:** Flat solid `#EE5A24` or `#0B72B9` tag with uppercase `label-sm` Inter typography, 2px horizontal padding, 0px shadow.

### Form Inputs & Selectors
- Background `#FFFFFF`, text `#0F172A`, border `1.5px solid #CBD5E1`.
- Focused state transitions to `2px solid #1FABEC` with zero halo or outer glow.
- Error state: `2px solid #EF4444`.

### Cards & Route Containers
- White background (`#FFFFFF`), crisp `1.5px solid #E2E8F0` edge boundary, `4px` corner radius.
- Highlighted AI-optimized itineraries feature an uninterrupted vertical 4px left-border strip in solid `#F5622E`.
- Day groupings use solid `#1E4E79` pill headers directly seated on the card border.

### Checkboxes & Radio Controls
- Solid geometric square (`4px` radius) or circle with a `1.5px solid #0F172A` container. Checked state fills completely with solid `#0B72B9` and a white `#FFFFFF` icon mark.

### Domain-Specific Components
- **Consensus Barometer:** Split-segment horizontal data bar rendered in solid flat blocks (e.g., Green `#10B981`, HarmoBlue `#1FABEC`, and HarmoOrange `#F5622E`) indicating voting percentages across group members.
- **Waypoint Timeline Node:** A solid `#1FABEC` circular 12px dot joined by a vertical 2px solid `#CBD5E1` guide line, switching to `#F5622E` for user-selected route segments.