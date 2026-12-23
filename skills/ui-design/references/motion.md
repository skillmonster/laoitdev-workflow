# Motion (library-agnostic)

Read when a screen has motion, when you write a `Motion:` line, or when the brief sets a motion level. The values are starting defaults, not measured ones. A design system's own motion rules win (section 0 of `SKILL.md`). How to build each item belongs to the theme skill of the stack (`references/motion.md` there).

## 0. How to judge a motion
Severity words are the ones of `ux-heuristics` section D (Nielsen 0-4): Blocker 4, Major 3, Minor 2, Nit 1. Same issue, same severity. Reviewers report Blockers and Majors only.
- **Blocker** (4: the user is harmed or cannot use the screen; accessibility; the numbers were checked against the W3C text of WCAG 2.2, and `accessibility.md` lists the rest): content that moves by itself for more than 5 s with no pause, stop or hide (2.2.2); anything that flashes more than 3 times a second (2.3.1); an animation that ignores `prefers-reduced-motion` (rule 5; 2.3.3 is level AAA, the team treats it as a Blocker).
- **Major** (3: friction across a flow; team policy, not a standard): a rule of sections 1a, 2, 3 or 4 is broken (a property other than `transform` or `opacity`, a level above the one in force, a duration more than about 25% outside its range, a kind not allowed for the Personality). A deviation needs a one-line reason in the `Motion:` line, or one of the exceptions in section 2a.
- **Minor** (2): a duration up to about 25% outside its range in section 2 on one element, with no rule broken and no change to what the user can do. The 25% is this team's choice, not measured.
- **Nit** (1): wording or format of the `Motion:` line (missing `default` mark, order of fields).
- **Taste** (not a severity): how it feels. Reviewers do not judge it; it is the user's call.

## 1. Level
Four levels, each including the one before it: `none | minimal | default | rich`.
- `none`: no custom motion. Components keep only the motion their library gives them.
- `minimal`: motion that reports status only: hover, focus and press feedback; toggles; expand and collapse; overlays (dialog, drawer, menu, popover, toast); loading (skeleton, spinner, progress bar). Nothing moves when content arrives; no list animation, route transition or spring.
- `default`: `minimal` plus route fade, list add, remove and reorder, counter bump, carousel, success check, and the small press spring where section 3 allows it. The table in section 2, adjusted by section 3.
- `rich`: `default` plus one signature moment per screen, stagger, drag and swipe, scroll effects, ticker, ambient motion and other decoration. Still inside the design system and the rules in section 4.

### 1a. Which level applies
The first source that states one wins: the design system; the `Motion:` line of the screen; `Motion: <level>` under `Constraints` in `00-brief.md`; a `Motion level:` line in `conventions:` of `AGENTS.md`; then the starting level of the Personality:

| Personality | Starts at | May be raised to |
|---|---|---|
| Work tool, Back office | `minimal` | `default` |
| Official service | `minimal` (fades only, section 3) | `default` |
| Customer app, Self-serve | `default` | `rich`, only when the user or the design system asks |
| `mixed` role | decided per screen, each with its Personality (`SKILL.md` section 1) | as its row |

- **Raising** needs one line of reason, in the place that sets the level, and the list of what is allowed beyond the starting level (for example `list add 200 ms, route fade 150 ms`). Items not listed keep the starting level. In a Work tool, Back office or Official service, `rich` needs an explicit instruction (defined in `SKILL.md` section 0: a line in `Constraints`, `conventions:` or the design system, never a wish in `Goal`); an agent never raises a level by itself, it puts the question under `Open questions`.
- **Lowering** is always allowed.
- The Blockers of section 0 do not depend on the level.

## 2. Table by kind
| Kind | Enter | Exit | Easing |
|---|---|---|---|
| Hover, focus, press feedback | 100-150 ms | same | ease-out |
| Toggle, checkbox, tab indicator | 150-200 ms | same | ease-out |
| Menu, popover, tooltip | 120-180 ms | 80-120 ms | ease-out in, ease-in out |
| Dialog, drawer, sheet | 180-250 ms | 150 ms | ease-out in, ease-in out |
| Expand, collapse | 200-250 ms | same | ease-in-out |
| Route change | fade 150 ms, or none | none | ease-out |
| List add, remove, reorder | 200-300 ms | 150-200 ms | ease-out, or a spring |
| Toast | 200 ms | 150 ms | ease-out |
| Skeleton shimmer | loop of 1.2-1.6 s | | linear |

Exits are shorter than enters. Nothing in app UI lasts longer than 400 ms, except the exceptions in section 2a.

### 2a. Exceptions to the 400 ms limit
- **Loading indicators** (route progress bar, spinner, skeleton loop): they show waiting, so they may run longer or loop. Under reduced motion they stop or become static.
- **One signature moment per screen**, up to about 700 ms, only at level `rich` or where the design system defines one for a Customer app (section 3), and only as the answer to something the user just did (for example an item flying to the cart). It never blocks input (rule 3), and reduced motion replaces it with a count or opacity change.

### 2b. Micro-interaction: an action that changes something the user owns
For an action on the cart, a balance, tokens or a saved item, show at least two cues from this list: the control changes state ("Add" becomes "In cart · 1"); a cue travels from the control to the place that changed; the counter at the destination changes; a toast confirms. Work tool and Back office use the first and last only. Each cue keeps its own duration from the table; the whole sequence may run longer only as a signature moment (2a).

### 2c. Carousel and anything that advances by itself
It has previous and next controls and works by swipe on touch. If it advances by itself it also has a pause or stop control, stops while hovered or focused, and does not advance under reduced motion. Cards move with `transform` and `opacity` only.

## 3. By Personality (from `SKILL.md` section 1)
The Personality sets the starting level (section 1a) and these limits at any level, except for a motion that an explicit instruction names (`SKILL.md` section 0: a `Motion:` line under `Constraints`, `conventions:` or the design system, for example `allowed: count-up`): that motion is allowed at the level the instruction gives, with the durations and reduced-motion rules of this file.
- **Work tool, Back office:** the low end of each range; no motion when content arrives; no spring except for drag; no route transition.
- **Customer app:** the table as written; one signature moment only if the design system has one. A press or toggle may use a spring with little overshoot (bezier control point at most 1.15) on top of the table.
- **Self-serve:** step changes may fade or slide for 200-250 ms; a success may confirm with one short check animation. The small press spring of Customer app applies here too.
- **Official service:** fades only, 150 ms or less; no loops.

## 4. Rules
1. Move only `transform` and `opacity`. Color, background and shadow may change on hover and focus. Never animate width, height, top, left or margin; use the library's collapse component for height.
2. Each motion shows where something came from, what changed, or that the system responded. Anything else is cut.
3. Input never waits for an animation, and animations can be interrupted. An interrupted or skipped animation still ends in the right state: never rely on `transitionend` or `animationend` alone to set it.
4. Data arrival causes no layout jump; a skeleton has the shape of the final layout. Stagger only 5 items or fewer, 30 ms apart, and never in a Work tool or Back office. A list longer than 5: the first 5 stagger and the rest appear with no motion (never join the 5th item's timing); a longer stagger is a decision for the user under `Open questions`.
5. Reduced motion (`prefers-reduced-motion: reduce`): remove movement and scale, keep opacity fades at 100 ms or less (or none), stop looping animations (a shimmer becomes static). The design system's own rule wins.
6. Optimistic update for toggles and reorders where the contract allows a rollback: the new state shows at once.

## 4a. More detail
- `motion-catalog.md`: every kind of motion with duration, easing, reduced-motion variant, level and source. Read it when a kind is not in the table above.
- `motion-performance.md`: how to measure smoothness. Read it before calling any motion smooth.

## 5. In the spec
Per screen: `- Motion (level: <none|minimal|default|rich>; source: <where section 1a found it>): <element -> kind, duration, trigger>, ...` or `none`. A raised level adds `raised: <reason>; allowed beyond <starting level>: <items>`. Mark values taken from this file with the word `default`. Elements not listed move only through their component's built-in motion. Motion above the level of the screen is a Major unless an explicit instruction allows it (`SKILL.md` section 0). A level of `none` gives `none` on every screen. Stills cannot show smoothness, so a reviewer checks the lines and the reduced-motion rule, and the feel is the user's call.
