# Motion performance (smoothness you can measure)

Read when a screen has custom motion and someone asks whether it is smooth, or before closing a motion review. Smooth is measurable; feel is not (`motion.md` section 0). The thresholds are common practice, not measured on this team's devices: check them on a mid-range phone, not on the developer's machine.

## What makes it smooth
- **Move only `transform` and `opacity`** (rule 1 of `motion.md`). They run on the compositor, so a busy main thread does not stall them. Width, height, top, left, margin and box-shadow on large areas force layout or paint every frame.
- **One frame is about 16.7 ms at 60 Hz and 8.3 ms at 120 Hz.** Smoothness is steady frames, not a good average: one 100 ms frame in a 700 ms animation is visible.
- **Prefer CSS transitions, CSS keyframes and the Web Animations API** over a JavaScript loop that sets styles. If JavaScript must drive a value, use the elapsed time of the frame, never a frame count, so a 120 Hz screen does not run twice as fast.
- **`will-change`** only on an element that is about to animate, and removed afterwards. Never on many elements at once: each one costs memory.
- **Text can blur while it moves** under `transform`. Do not scale text; move it by whole pixels when it must stay sharp.
- **No layout shift from motion.** An element that appears reserves its space first (rule 4 of `motion.md`).
- **Battery.** A loop that never ends (skeleton, ambient) stops when its element leaves the screen or the tab is hidden.

## How to check
1. List what moves: for each animated element, the properties in its `transition` or keyframes (computed style). Any property other than `transform`, `opacity`, color on hover or focus is a Major finding.
2. Count what runs at once: `document.getAnimations().length` during the busiest moment. More than about 5 at once on one screen needs a reason.
3. Sample frames while the interaction runs: record the gap between `requestAnimationFrame` calls. Report the worst gap and how many gaps exceed 25 ms (20 ms at 120 Hz is a stricter bar; say which screen refresh rate was used).
4. Check on a throttled CPU (browser DevTools, 4x slowdown) when a phone is the real target. A pass only on the fast desktop is not a pass.
5. Report `not measured` for anything not run. Never write "smooth" from reading CSS alone: CSS shows that it can be smooth.

## Report lines
`Smooth: properties <ok | list>; running at once <n>; worst frame gap <ms> over <duration> on <device or throttle>; not measured: <list>`
