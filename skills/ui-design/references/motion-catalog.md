# Motion catalog (every kind, with its source)

Read when a screen has a kind of motion that `motion.md` section 2 does not list, or when you need the reduced-motion variant and level of a kind. `motion.md` decides (levels, exceptions, judging); this file lists. A design system's own rules win.

**Level column.** The lowest level at which the kind is allowed (`motion.md` section 1): `minimal` (status only), `default`, `rich`. A level includes the ones before it, and the Personality can still cap it (`motion.md` section 1a and 3).

**Source column.** `T` = the table in `motion.md`. `B` = measured on benefit.laoit.dev (one product, mobile view; an example, not a rule). `G` = general practice, not verified. `none` = no rule yet: do not invent a value; put the need under `Open questions` and ask the user.

**Names.** Terms in general use for the same thing, so a search or a brief can use either: fly-to-cart or add-to-cart animation (the item flies to the cart; it is a pattern built from a path motion plus feedback, not a separate animation type; FLIP is the usual technique for building it with `transform`); counter bump (badge pop); skeleton (shimmer, placeholder); shared-element transition (a card grows into its page); accent animation (draws the eye to a detail), hero animation, loading animation, interactive animation, hover animation and special motion effects (the six types in the design4users article "Web animation", which gives no durations or easing, so these rows carry source `none`). These names are common practice, not from a standard.

## Feedback
| Kind | Use when | Duration | Easing | Build | Reduced motion | Level | Source |
|---|---|---|---|---|---|---|---|
| Hover, focus, press | any pressable | 100-150 ms | ease-out | CSS transition | keep color change, drop movement | minimal | T |
| Press spring | main button | 340 ms | small spring (control point at most 1.15) | CSS `transform` | drop | default; Customer app and Self-serve only | B |
| Ripple | Material buttons | library's | library's | library | off | minimal | G |
| Shake on error | invalid field | 300-400 ms | ease-out | CSS keyframes | drop; text and color carry the error | default | G |

## Transition
| Kind | Use when | Duration | Easing | Build | Reduced motion | Level | Source |
|---|---|---|---|---|---|---|---|
| Toggle, checkbox, tab indicator | state switch | 150-200 ms | ease-out | CSS | keep | minimal | T |
| Expand, collapse | details | 200-250 ms | ease-in-out | `Collapse` | instant | minimal | T |
| Menu, popover, tooltip | small overlay | in 120-180, out 80-120 ms | out in, in out | component | fade at most 100 ms | minimal | T |
| Dialog, drawer, sheet | large overlay | in 180-250, out 150 ms (B: sheet 280, backdrop 200) | out in, in out | component | fade at most 100 ms | minimal | T, B |
| Toast | short result | in 200, out 150 ms | ease-out | component | fade | minimal | T |
| Route change | new page | fade 150 ms or none | ease-out | CSS | none | default | T |
| Shared element, View Transitions | card grows into its page | none | none | View Transitions API | none | rich | none |

## List
| Kind | Use when | Duration | Easing | Build | Reduced motion | Level | Source |
|---|---|---|---|---|---|---|---|
| Add, remove, reorder | list changes | in 200-300, out 150-200 ms | ease-out or spring | `motion` `layout` | instant | default | T |
| Stagger | at most 5 items | 30 ms apart | ease-out | `motion` | off | rich; never in Work tool or Back office | T |
| Swipe to delete, drag | user moves an item | none | spring (drag only) | `motion` drag | off | rich | T in part |
| Optimistic update | toggle, reorder | at once | none | client state | same | minimal | T |

## Loading
| Kind | Use when | Duration | Easing | Build | Reduced motion | Level | Source |
|---|---|---|---|---|---|---|---|
| Skeleton shimmer | data takes over 300 ms | loop 1.2-1.6 s (B: 1.4 s, appears after 160 ms) | linear | CSS keyframes | static | minimal | T, B |
| Spinner | short action, unknown length | loop (B: 0.7 s) | linear | CSS | slower or static | minimal | B |
| Route progress bar | page load | exception 2a (B: 6 s) | linear | CSS | full width at once | minimal | B |
| Pull to refresh | mobile list | loop while busy (B: 0.8 s) | linear | CSS | static | minimal | B |

## Attention and reward
| Kind | Use when | Duration | Easing | Build | Reduced motion | Level | Source |
|---|---|---|---|---|---|---|---|
| Counter bump | cart or badge count changes | 120 + 320 ms (B) | ease-out or spring | CSS keyframes | number changes at once | default | B |
| Fly-to-cart (an item flies from the control to the cart) | cart, balance or token action | up to 700 ms, signature moment (2a) | ease-out | WAAPI or `motion` | counter bump instead | rich | B |
| Number ticker, count-up | balance changes | 700 ms (B) | ease-out | CSS or JS | final value at once | rich | B |
| Success check | task done | short | ease-out | SVG draw | shown at once | default; Self-serve | T in part |
| Accent highlight (one time) | draw the eye to one detail: a keyword, button, menu item or card | none | none | CSS | static highlight (color or outline change) | rich | none |
| Pulse, ring | draw the eye to a change; a repeat is allowed only if it stops by itself within 5 s or has a stop control (WCAG 2.2.2) | none | none | CSS | static | rich | none |
| Confetti, particles | large success | none | none | canvas | off | rich | none |

## Carousel and cards
| Kind | Use when | Duration | Easing | Build | Reduced motion | Level | Source |
|---|---|---|---|---|---|---|---|
| Carousel slide | several featured items | 480 ms move, 300 ms fade (B) | ease-out | `transform`, `opacity` | no auto-advance; rules in `motion.md` 2c | default | B |
| Card flip | back side of a card | none | none | CSS 3D transform | fade between faces | rich | none |

## Scroll, data, ambient, other
| Kind | Use when | Duration | Easing | Build | Reduced motion | Level | Source |
|---|---|---|---|---|---|---|---|
| Scroll reveal | content appears on scroll | none | none | IntersectionObserver or CSS scroll-driven | shown at once | rich | none |
| Shrinking sticky header | scroll down | none | none | CSS scroll-driven | no shrink | rich | none |
| Parallax | background slower than content | none | none | CSS scroll-driven | always off (can cause dizziness) | rich | none |
| Chart draw | first render of a chart | none | none | SVG or chart library | shown at once | rich | none |
| Ambient drift, bob | decoration | slow loop | ease-in-out | CSS | static | rich | B (names seen, use not checked) |
| Lottie, Rive | designer-made animation; the agent does not draw the file or add the library (`illustration.md` sections 1 and 3); one that plays by itself for more than 5 s needs pause, stop or hide (WCAG 2.2.2) | per file | per file | library | first or last frame | rich | none |
| Splash, onboarding | first launch | none | none | none | skipped | rich | none |
| Streaming text | AI or live output | none | none | JS | all text at once | default | none |
| 3D, shader | hero visual | none | none | WebGL | still image | rich | none |
| Hero animation | the large image under the header of a marketing or brand page; out of scope for app screens (use `frontend-design`) | none | none | per file | first or last frame | rich | none |
| 404 or empty-page animation | a playful error or empty page | none | none | CSS, Lottie | still image | rich | none |
