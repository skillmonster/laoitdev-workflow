# Craft checks (step 9 of `ui-audit`)

Read only when step 9 runs. Every check is advisory: a hit never counts toward pass or fail. Thresholds are the detector rules of Impeccable (Apache-2.0), rewritten.

- C1 side stripe: one side border >= 2px and (all other sides <= 1px, or that side >= 2x the widest other), non-neutral color, on a box whose far corners are >= 4px (any radius when the width is >= 3px); or an inset box-shadow with x, blur and spread 0 and |y| of 3-12px. Skip a, button, nav, input, li, tr, td, th, pre, code, [aria-current] and selected rows.
- C2 border accent on rounded: a top or bottom border >= 2px on a box with border-radius > 0, and thicker than the other sides (the other sides <= 1px, or this side >= 2x the widest other). A full 2px border (an error field, a focus state, a stepper dot) is not a hit.
- C3 gradient text: background-clip:text with a gradient whose stops differ.
- C4 gray on color: gray text (its RGB spread is at most 15% of its brightest channel, so Tailwind grays count; its brightest channel is between 60 and 215, so white and near-black text are not gray) on a background whose RGB channels differ by 40 or more (a pale background, OKLCH lightness >= 0.9, also needs chroma >= 0.09).
- C5 purple default: text with CIE LCh hue 260-310 and chroma >= 50 that is an h1-h3, or is >= 20px with HSL saturation >= 0.3 (both need the chroma, or dark slate text counts); linear-gradient fills (not a conic-gradient chart) that mix a purple stop with a blue, cyan or pink stop. Use the LCh hue, not the HSL hue: Tailwind violet-500 (`#8b5cf6`) is HSL hue 258, outside the range, but LCh hue 307.
- C6 glow (Customer app only): a colored box-shadow or text-shadow (chroma > 30), blur > 4px, blur x alpha >= 3, lit area <= 2x the element, on a background of luminance < 0.1; or a radial-gradient from a saturated color (RGB spread >= 24, first stop alpha < 0.7) to a transparent last stop, on a dark page, with no stop at 24px or less.
- C7 icon tile: a box 32-128px each way, width/height 0.7-1.4, tinted (alpha >= 0.05) or bordered, radius < half its width, holding an icon under 0.95 of it, directly above a heading (within 4px).
- C8 eyebrow, kicker, numbered label: text <= 14px (2-60 chars) above an h1 >= 32px with letter-spacing >= 1.6px or 0.08em; an uppercase label of 2-34 chars above an h1-h4 >= 20px with letter-spacing >= 0.06em; two or more tiny index labels (01, 02) beside h2-h4.
- C9 flat type scale: 3 or more sizes (8-200px) among h1-h6, p, li, td, th, dd, blockquote, figcaption where the largest step between neighbours is under 1.25x.
- C10 italic serif display: an h1, or an h2 >= 48px, italic, in a serif face, at >= 48px.
- C11 default Latin face: the first Latin family of headings or body, or a Google Fonts link, is on the list in `frontend-design`, unless the design system or theme names it.
- C12 monotonous spacing: of 10 or more padding, margin and gap values between 0 and 200px (rounded to 4px), one non-zero value is used more than 60% of the time and 3 or fewer distinct non-zero values exist. (The detector counts declarations in CSS text; computed styles are a close approximation.)
- C13 nested card (the project's card selector). C14 Latin text lines over 80ch at 1280 (count the characters on a real line, not the width of the box: a short one-line paragraph in a wide box is not a hit).
- C15 letter-spacing: any negative value on Lao text; on Latin below -0.07em under 40px or below -0.09em from 40px; above 0.05em on body text. text-align: justify on Lao text. The Lao items are this team's default, not tested with real Lao strings.
- C16 icon buttons whose only content is an emoji.
- C17 the same literal text 3 or more times in one container (card, li, section); heading levels that skip (h1 to h3).
- C18 (marketing pages only) 8 or more em dashes with fewer than 500 characters per dash.
- C19 (brand-facing pages only) cream page: the body or main background has its lowest RGB channel >= 209, R >= G >= B and R - B between 6 and 48.
- C20 (marketing pages only) oversized headline: an h1 >= 72px with 40 or more characters that fills at least 28% of the viewport height or 25% of its area (the viewport is the one you captured: say its size in the row).
