---
name: ui-audit
description: "Audit a running web page or app in the browser for accessibility and mobile/responsive problems: contrast, control names, labels, focus, target size, reflow at 320 px, text spacing, color-only status, and how it follows the ui-design rules. Use when the user asks to check, review or audit a live or local page (for example 'check this page', 'is it accessible', 'does it work on mobile', 'check the cards and buttons'). Reads the rendered page; it does not edit code. For motion use motion-audit; for a Figma file use design-audit; for a written spec use ux-heuristics."
---

# UI audit (live page)

Criteria and tiers come from `ui-design` `references/accessibility.md` (WCAG 2.2 rules, Blocker/Major) and `references/responsive.md` (widths, touch, layout). Read both first, except inside the visual loop of the `frontend` agent: there the thresholds in the steps below are enough. A design system on the page's project wins over their team defaults. Motion belongs to `motion-audit`; run it as well when the user asks about animation.

## Before you start
- Use the browser pane. If the page shows a sign-in, ask the user to sign in themselves in the pane. Never type a password, even one pasted in chat, unless your instructions allow it for the user's own local or test environment.
- Read-only by default: look, scroll, hover, open and close. Ask before any click that spends, sends, buys, deletes or changes data. If you change something to test it, say what and offer to undo it.
- State the viewport for every finding. Check at least 320 and one phone width (360-430) for phone-first screens, and desktop for desktop-first ones; resize with the browser tool.

## Steps
1. **Structure and names.** List controls with no accessible name (icon buttons, links with only an image), images without `alt`, inputs without a label tied to them, a missing `lang` on `<html>`, skipped heading levels, clickable `div`s without a role.
2. **Contrast.** For text and for control borders and icons, compute the ratio from computed colors against the effective background. Report text under 4.5:1 (large text 3:1) and component parts under 3:1. Over an image, gradient or transparent layer the script cannot know the background: list those as `not checked` and judge from a screenshot only as a hint.
2b. **Text size.** List every visible element with its own text whose computed font size is under the body size (the project's rule when it has one, for example 16 px for Lao; else `document.body`'s). Library components set their own sizes (a small button or toggle, a tooltip, a chip, a table cell), so open tooltips and menus before you run the scan; a theme that patches one component leaves the others small (the dry run claimed 16 px buttons while a `ToggleButton` rendered 13 px).
3. **Target size.** List visible controls under 24 by 24 CSS px (Blocker, 2.5.8) and, on phone-first screens, main controls under 44 by 44 (Major, team default).
4. **Reflow and spacing.** At 320 px wide, check for horizontal scrolling of the page (`scrollWidth` against `clientWidth`) and clipped text. Apply the text-spacing values of 1.4.12 with an injected style and look for clipped or overlapping text; remove the style afterwards.
5. **Focus.** Tab through the screen (key presses): focus is visible on each control, follows reading order, is not hidden behind a fixed bar (2.4.11), and an opened dialog takes and returns focus. Escape closes overlays. On each focused control also check that the ring is not clipped: an ancestor with `overflow` other than `visible` whose box ends within the ring's width of the control's box cuts the ring on that side (a `Switch` wrapper with `overflow: hidden`, a full-width `MenuItem` inside a scrolling menu).
6. **Color-only meaning and gestures.** From screenshots and the DOM: status, errors and selection also carry text or an icon; swipe or drag actions have a tap alternative.
7. **Fixed bars and keyboard.** Check that fixed headers, bottom bars and toasts do not cover the last content or a focused field.
8. **Judge.** Sort findings with the tiers of `accessibility.md` section 1. Measured values are facts about this page; thresholds are the cited criteria or marked team defaults.
9. **Craft (advisory).** Patterns from `ui-design` `references/craft.md`, found by `page.evaluate` at 1280 and at the phone width (web only; a Flutter role writes `Craft: n/a, mobile`). Report `Craft: <id> <count> <selector>` or `not checked: reason`. Skip a hit that the project's design system defines (cite the token or component). Craft never counts toward pass or fail and is not a severity tier. Thresholds are the detector rules of Impeccable (Apache-2.0), rewritten.
   - Run it for a Customer app, Self-serve or brand-facing page, a page with no known Personality, or when the user asks. For a Back office, Work tool or Official service screen with a design system write `Craft: n/a, <Personality>`: `effects.md` already covers it.
   - The checks C1 to C20 with their thresholds are in `references/craft-checks.md`; read it only when this step runs.

## Snippets (adapt; run in the page)
Run `innerWidth` first. If it is 0 the browser pane is hidden or has no size: sizes, overflow and contrast results are not valid. Show the pane (`tabs_select`) or set a size (`resize_window`) and run again.
```js
// controls without a name, images without alt, inputs without a label
const name=e=>(e.getAttribute('aria-label')||e.getAttribute('aria-labelledby')||e.textContent||e.getAttribute('title')||e.querySelector('img[alt]')?.alt||'').trim();
({
 noName:[...document.querySelectorAll('button,[role=button],a[href]')].filter(e=>!name(e)).map(e=>e.outerHTML.slice(0,90)),
 noAlt:[...document.images].filter(i=>!i.hasAttribute('alt')).map(i=>i.src.slice(-40)),
 noLabel:[...document.querySelectorAll('input:not([type=hidden]),select,textarea')].filter(e=>!(e.labels?.length||e.getAttribute('aria-label')||e.getAttribute('aria-labelledby'))).map(e=>e.outerHTML.slice(0,90)),
 lang:document.documentElement.lang
})
// small targets (CSS px), visible controls only
[...document.querySelectorAll('button,a[href],input,select,[role=button]')].map(e=>[e,e.getBoundingClientRect()]).filter(([e,r])=>r.width&&r.height&&(r.width<24||r.height<24)).map(([e,r])=>[Math.round(r.width),Math.round(r.height),e.outerHTML.slice(0,70)])
// contrast of a text element against its nearest opaque background
const lum=c=>{const [r,g,b]=c.match(/\d+(\.\d+)?/g).slice(0,3).map(v=>{v/=255;return v<=.03928?v/12.92:((v+.055)/1.055)**2.4});return .2126*r+.7152*g+.0722*b};
const bg=e=>{for(;e;e=e.parentElement){const c=getComputedStyle(e).backgroundColor;if(c&&!/rgba\(.*,\s*0\)|transparent/.test(c))return c}return 'rgb(255,255,255)'};
const ratio=e=>{const a=lum(getComputedStyle(e).color),b=lum(bg(e));return ((Math.max(a,b)+.05)/(Math.min(a,b)+.05)).toFixed(2)};
// page overflow at the current width
[document.documentElement.scrollWidth,document.documentElement.clientWidth]
// text under the body size (set min to the project's rule, e.g. 16); open tooltips and menus first
const min=parseFloat(getComputedStyle(document.body).fontSize);
[...document.querySelectorAll('body *')].filter(e=>e.getClientRects().length&&[...e.childNodes].some(n=>n.nodeType===3&&n.textContent.trim())).map(e=>[parseFloat(getComputedStyle(e).fontSize),e.tagName,String(e.className).slice(0,40),e.textContent.trim().slice(0,30)]).filter(([s])=>s<min)
// focus ring clipped by an ancestor (run after Tab; ring = outline width + offset, 3 px covers the MUI default)
const el=document.activeElement,r=el.getBoundingClientRect(),ring=3,clips=[];
for(let p=el.parentElement;p;p=p.parentElement){const b=p.getBoundingClientRect();if(getComputedStyle(p).overflow!=='visible'&&(r.left-b.left<ring||b.right-r.right<ring||r.top-b.top<ring||b.bottom-r.bottom<ring))clips.push(p.tagName+' '+String(p.className).slice(0,40))}
[el.outerHTML.slice(0,70),clips]
```
Contrast from the script ignores images, gradients and alpha colors: treat those results as hints.

## Report
- Page, viewport(s), what was triggered, what was changed on the page and whether it was undone.
- A table: finding, where (selector or screenshot), criterion or rule, tier, fix in one line.
- Craft (advisory): a table of id, count, selector and fix in one line; or `none found`; or `not checked: reason`.
- `Not checked:` screen reader behavior, real devices, states not reached, backgrounds the script cannot measure.
- A line on what the audit cannot show: whether the page is easy to use, and how Lao text reads in a screen reader.
