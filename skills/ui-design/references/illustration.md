# Illustrations and animated images (Lottie, Rive, SVG, image files)

Read when a screen needs an illustration, a hero image, a voucher or card picture, an empty-state picture or any animated image, or when you write an `Images:` line. A design system's own rules win (section 0 of `SKILL.md`). How to load and play a file belongs to the theme skill and the libraries the project already has. Source labels as in `motion-catalog.md`: `G` general practice, not verified; `none` no rule yet (ask the user, never invent a value).

## 1. Where the picture comes from
An agent does not draw illustrations. A picture with depth, shading or a character style comes from a designer, the design system, or a file the user supplies. An agent may write only simple geometric SVG (a line, a basic shape, a plain icon from the project's icon set). When no file exists, the spec names a placeholder and lists the need under `Open questions`: what the picture shows, size, and who supplies it.

## 2. Kinds
| Kind | Use when | File | Reduced motion | Level | Source |
|---|---|---|---|---|---|
| Raster image | a picture with depth or photo detail | PNG, WebP or AVIF from the designer | not applicable | any | G |
| SVG | simple shapes, large icons, logos | `.svg`, colors from tokens where it must follow the theme | not applicable | any | G |
| Lottie | a short animated illustration made by a designer | `.json` or `.lottie` | first or last frame, no playing | `rich` | none |
| Rive | an interactive or state-driven animation made by a designer | `.riv` | first or last frame | `rich` | none |
| 3D, shader | a 3D hero | per project | still image | `rich` | none |

## 3. Using a library
1. Use the player the project already has in `package.json`. If none is installed, do not add one: put the need under `Open questions` (name the file, the library, why a still image is not enough) and wait for the user's yes. After a yes, add it with the project's package manager.
2. The agent never edits or invents the animation file. A file it was not given is not a reason to hand-write one.
3. Load lazily when the picture is below the first screen or only plays on demand. The size limit of a file is `none`: ask.

## 4. Rules
1. **Reserve the space.** Give the picture a fixed width and height or aspect ratio so nothing jumps when it loads (`motion.md` rule 4).
2. **Accessibility** (`accessibility.md`): a picture that carries meaning has a text alternative in `lo` and `en`; a decorative one is hidden from assistive technology. Text never lives only inside a picture.
3. **Playing:** an animation that plays by itself for more than 5 s has pause, stop or hide (WCAG 2.2.2), or plays once. Under reduced motion it shows one frame. It never blocks input and never starts on page load in a Work tool or Back office.
4. **Contrast:** text over a picture or a gradient passes contrast at the worst point behind it (`effects.md` rule 2).
5. **Theme:** a picture used on both light and dark pages is checked on both, or has two files.
6. **Sizes:** give a raster image the sizes the layouts need (phone, desktop) instead of one large file. How many and which is `none`.
7. **Personality:** Back office, Work tool and Official service use no illustration except a small empty-state picture or a project icon; Customer app and Self-serve may use illustrations from the design system.

## 5. In the spec
Per screen: `- Images: <element -> kind, source (design system | designer file | placeholder), text alternative or "decorative", size or aspect ratio>, ...` or `none`. A picture with no file yet goes under `Open questions`.
