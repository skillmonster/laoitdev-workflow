---
name: frontend-design
description: "Aesthetic direction for UI — palette, typography, layout, and the one deliberate design risk that makes a screen not look like a templated default. Use this before laying out any brand-new screen, and whenever the user says a page/component 'looks generic', 'looks like AI made it', 'looks boring/bland/cookie-cutter', asks for a 'visual refresh', 'make this feel more premium/polished/distinctive', or pushes back on a design as forgettable — even if they don't use the word 'design'. This sets creative direction; frontend-theme-mui / frontend-theme-shadcn then implement that direction with this project's actual components and tokens."
license: Complete terms in LICENSE.txt
---

# Frontend Design

Approach this as the design lead at a small studio known for giving every client a visual identity that could not be mistaken for anyone else's. This client has already rejected proposals that felt templated, and is paying for a distinctive point of view: make deliberate, opinionated choices about palette, typography, and layout that are specific to this brief, and take one real aesthetic risk you can justify.

---

## Hard Ban List — never produce these

Every item below is banned by default. If a brief explicitly asks for one, note the exception and why; otherwise treat any output containing one as a failure.

**Typography & copy:**
- Em-dashes and en-dashes everywhere — use hyphens or restructure the sentence
- Section-numbering eyebrows (00 / INDEX, 001 · Capabilities) — use plain language unless the content is a genuine ordered sequence
- Hero version labels (V0.6, BETA, INVITE-ONLY) — only if this is an actual product-launch brief
- Fake "gradient text" clipping (`background-clip: text`) used purely for decoration

**Imagery & decoration:**
- Photo-credit captions used as decoration — only real attribution
- Pills overlaid on images — use captions below instead
- Hero decoration text strips (BRAND. MOTION. SPATIAL.) — if it says nothing, remove it
- Hand-rolled decorative SVG illustrations that aren't genuine icons

**Layout & components:**
- Three-equal-card feature rows — use 2-column zig-zag or asymmetric grids instead
- `border-top` + `border-bottom` on every row in a list or table — use cards or spacing instead
- Div-based fake product UI (fake task lists, fake terminals, mock dashboards) — show real content
- Decorative status dots — zero unless they carry real semantic state
- Scroll cues (animated arrows, "Scroll to explore" labels)
- Locale, city, time, or weather strips — irrelevant for 99 % of briefs
- Version footers on marketing pages (v1.4.2, Build 0048)

**Color & motion:**
- AI-purple (`#8B5CF6` territory) + mesh blob gradients — use a neutral base with one high-contrast accent
- Warm cream (`#F4F1EA`) + terracotta — only if the brief explicitly calls for it
- Near-black + single acid-green or vermilion — only if the brief explicitly calls for it
- Hand-rolled scroll listeners (`window.addEventListener('scroll')`) — use GSAP ScrollTrigger, Motion `useScroll`, IntersectionObserver, or CSS scroll-driven animations

---

## Three Consistency Locks — set once, never break mid-page

1. **One accent color.** Pick one accent; use it consistently everywhere. Never introduce a second accent for variety.
2. **One corner-radius system.** Commit to all-sharp (0 px), all-soft (8–12 px), or all-pill. Do not mix within a page.
3. **One page theme.** Light, dark, or auto — chosen once at page level. No mid-page theme shifts.

---

## Ground it in the subject

If the brief does not pin down what the product or subject is, pin it yourself before designing: name one concrete subject, its audience, and the page's single job, and state your choice. If there's any information in your memory about the human's preferences, context about what they're building, or designs you've made before — use that as a hint. The subject's own world, its materials, instruments, artifacts, and vernacular, is where distinctive choices come from. Build with the brief's real content and subject matter throughout.

---

## Direction, default faces, light or dark (brand-facing screens and new design systems)

- When `00-brief.md` has `Direction: <sentence>`, it is the user's thesis. Build the Signature and the token brainstorm inside it; never replace it with your own. `Direction: none` means no thesis was given: follow the nearest existing screen and list options under Open questions.
- A Direction never raises a motion level or an effect: those still need an explicit `Motion:` or `Effects:` line (`ui-design` `SKILL.md` section 0).
- Neutrals may lean a few percent toward the brand hue, and text on a colored surface is a shade of that surface's hue, never gray. Only where you create the palette: a design system or theme that has tokens keeps them.
- When you must propose a new Latin face, avoid the faces that detectors flag as overused (the list in Impeccable's detector): Inter, Roboto, Open Sans, Lato, Montserrat, Arial, Helvetica, Fraunces, Instrument Sans, Instrument Serif, Geist, Geist Mono, Mona Sans, Plus Jakarta Sans, Space Grotesk, Recoleta, unless the brief gives a reason. A design system's or theme's font is never replaced by this list. The Lao face is chosen first (`ux-heuristics` section B).
- Light or dark follows where and how the screen is used (a clerk's bright office, a citizen's phone at night). Write that one sentence in `Visual:`; do not take it from the category.

---

## Design principles

**Hero discipline.** The hero is a thesis — open with the most characteristic thing in the subject's world. Hard constraints: maximum two lines on desktop for the headline; maximum twenty words and four lines for subtext; primary CTA visible without scrolling; navigation single-line at desktop, maximum 80 px tall. A big number with a small label, supporting stats, and a gradient accent is the template answer — only use it if that is truly the best option.

**Typography carries personality.** Pair display and body faces deliberately; not the same families you would reach for on any other project. Set a clear type scale with intentional weights, widths, and spacing. Make the type treatment itself a memorable part of the design, not a neutral delivery vehicle.

**Structure is information.** Structural devices — numbering, eyebrows, dividers, labels — should encode something true about the content, not decorate it. Numbered markers (01 / 02 / 03) are only appropriate if the content actually is a sequence. Question every structural device before adding it.

**Motion deliberately.** This paragraph is for marketing and brand pages. For app and back-office screens the motion level of `ui-design` `references/motion.md` section 1a comes first (back office starts at `minimal`: no page-load sequence, scroll reveal or ambient motion). Think about where animation serves the subject: a page-load sequence, a scroll-triggered reveal, hover micro-interactions, ambient atmosphere. An orchestrated moment lands harder than scattered effects. Excess animation contributes to the feeling that the design is AI-generated — when in doubt, cut it. Durations, easing, the signature-moment exception, carousel and add-to-cart rules, and how to judge them (Blocker, Major, Minor, Nit; Taste is not a severity) are in the `ui-design` skill, `references/motion.md`; read it before choosing any value.

**Dark mode protocol.** When supporting dark mode: off-black and off-white — never pure `#000` or `#fff`. Maintain WCAG AA contrast and hierarchy parity between themes. Brand fidelity must hold in both.

**Match complexity to the vision.** Maximalist directions need elaborate execution; minimal directions need precision in spacing, type, and detail. Elegance is executing the chosen vision well.

---

## Process: brainstorm, explore, plan, critique, build, critique again

AI-generated design clusters around three looks right now: (1) warm cream background with a high-contrast serif and terracotta accent; (2) near-black with a single bright acid-green or vermilion; (3) broadsheet layout with hairline rules, zero border-radius, and dense columns. All three are legitimate for some briefs, but they are defaults rather than choices. Where the brief leaves an axis free, don't spend that freedom on one of these defaults.

Work in two passes. First, brainstorm a compact token system: **Color** — 4–6 named hex values. **Type** — typefaces for 2+ roles (a characterful display face used with restraint, a complementary body, and a utility face for captions or data if needed). **Layout** — a concept in one-sentence prose and ASCII wireframes. **Signature** — the single unique element the page will be remembered by.

Then review that plan against the brief and the ban list above before building. If any part reads like something you would produce for any similar brief, revise it and say what you changed and why. Only after confirming relative uniqueness should you write code, following the revised plan exactly.

When writing code, be careful of CSS selector specificity conflicts — selectors like `.section` and `.cta` can cancel each other out, especially with padding/margin between sections.

---

## Restraint and self-critique

Spend your boldness in one place. Let the signature element be the one memorable thing; keep everything around it quiet and disciplined. Cut any decoration that does not serve the brief. Build to a quality floor without announcing it: responsive down to mobile, visible keyboard focus, reduced motion respected. Before shipping, do a final pass with Chanel's mirror rule — remove one thing. Human creators remember what they've tried; jot short notes about past choices so you can do something new next time.

---

## Writing in design

Words appear in a design for one reason: to make it easier to understand, and therefore easier to use. They are design material, not decoration.

Write from the end user's side of the screen. Name things by what people control and recognize, never by how the system is built. A person manages notifications, not webhook config. Being specific is always better than being clever.

Use active voice as default. A control should say exactly what happens when it is used: "Save changes," not "Submit." An action keeps the same name through the whole flow. Cohesion and consistency are how people learn their way around.

Treat failure and emptiness as moments for direction, not mood. Explain what went wrong and how to fix it. Errors don't apologize, and they are never vague. An empty screen is an invitation to act.

Keep the register conversational and tuned: plain verbs, sentence case, no filler, tone matched to the brand and the audience. Let each element do exactly one job.
