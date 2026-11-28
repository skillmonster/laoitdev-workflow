---
name: motion-audit
description: "Audit the animation and motion of a running web page or app in the browser: what moves, how long, which easing, whether it is smooth, whether reduced motion works, and whether it follows the ui-design motion rules. Use when the user asks to check, review or audit animation, motion, transitions, smoothness, or how a page 'feels' (for example highlights, cards, add to cart) on a live or local URL. Reads the rendered page; it does not edit code. For writing a motion spec use ui-design; for building it use the theme skill."
---

# Motion audit (live page)

Rules and thresholds come from `ui-design` `references/motion.md` (levels, exceptions, severities Blocker/Major/Minor/Nit), `references/motion-catalog.md` (values per kind) and `references/motion-performance.md` (how to measure smooth). Read `motion.md` first. A design system on the page's project wins over those values.

## Before you start
- Use the browser pane. Open the URL; if it shows a sign-in page, ask the user to sign in themselves in the pane. Never type a password, even one the user pasted in chat, unless the site is the user's own local or test environment as your instructions allow.
- Ask before any click that spends, sends, buys, deletes or changes data. Adding to a cart is a change: say which item you added and offer to remove it afterwards, and remove it if asked.
- Say which viewport you tested (mobile, tablet, desktop). Resize with the browser tool when the target is not the default.

## Steps
1. **Static inventory.** In the page, read from the stylesheets: the `@keyframes` names and the selectors that use them, the `transition` of the elements under review (computed style: property, duration, easing), and every `prefers-reduced-motion` rule. Keyframes with no selector found are listed as `use not checked`; do not guess their use from the name.
2. **Trigger and capture.** For each element the user named, trigger it (hover, click, swipe, open) and capture: `animationstart` events, then `document.getAnimations()` about 100 ms later (name, duration, target). This shows what really runs, including animations set from JavaScript.
3. **Look.** Take a screenshot after the trigger. A still image cannot show smoothness: it shows layout, overlap and final state only.
4. **Smooth.** Follow `motion-performance.md` (properties, running at once, frame gaps). Report `not measured` for what you did not run.
5. **Reduced motion.** Static check: the `prefers-reduced-motion` rules from step 1 cover looping and long animations. Live check, only if the tool can emulate the media feature: reload, repeat step 2, and expect `getAnimations().length` of 0 after the short settle time. If it cannot be emulated, say so.
6. **Judge.** Find the level in force with `motion.md` section 1a (the project's design system, brief, `conventions:` in `AGENTS.md`, or the Personality of the page; ask the user when none is known) and say which you used. With no level known, report the measured values and give no verdict on the level. Sort findings by the severities of `motion.md` section 0: Blocker, Major (with the exception that may apply), Minor and Nit (list briefly; the report is about Blockers and Majors); Taste is not a severity and is not judged. Measured values from the page are examples of what the product does, not rules.

## Snippets (adapt; run in the page)
```js
// transitions of the first elements matching a selector
[...document.querySelectorAll(SEL)].slice(0,3).map(e=>{const s=getComputedStyle(e);return [e.className,s.transitionProperty,s.transitionDuration,s.transitionTimingFunction,s.animationName,s.animationDuration]})
// what runs now
[...document.getAnimations()].map(a=>[a.animationName||a.transitionProperty,a.effect.getTiming().duration,String(a.effect.target?.className).slice(0,30)])
// frame gaps during the next 2 s
await new Promise(r=>{const g=[];let t=performance.now();const f=n=>{g.push(n-t);t=n;g.length<120?requestAnimationFrame(f):r({worst:Math.max(...g),over25:g.filter(x=>x>25).length,frames:g.length})};requestAnimationFrame(f)})
```
Start the frame sampler first, then trigger the interaction while it runs.

## Report
- Page, viewport, what was triggered, what was changed on the page and whether it was undone.
- A table: element, what moves, duration, easing, result against the rules, tier.
- `Smooth:` line from `motion-performance.md`.
- `Reduced motion:` checked statically, live, or not checked.
- `Not checked:` every state, page, viewport and device not covered.
- A line on what the audit cannot show: feel, and anything behind a state you did not reach.
