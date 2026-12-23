---
name: flutter-app-ui
description: "UI standard for the Flutter base: the app's design tokens (AppColors, fonts, dark theme), flutter_screenutil use, shared widgets, assets via flutter_gen, i18n keys (lo_LA and en_US), and how the ui-design accessibility and responsive rules map to Flutter (Semantics, 48dp targets, text scale, SafeArea, reduced motion). Use when you build or change a screen or widget, pick a color or text style, add an image or icon, add a visible string, or write the Accessibility/Responsive lines of a design spec for this app. Read flutter-app-standard first. Bloc wiring is in flutter-app-state."
---

# UI standard (Flutter base)

This skill is the app's "theme skill" for `designer`, `ui-design` and `ux-heuristics`: those decide what a screen should look like; this one says how it is built here. The app has **no external design system or prototype** (`Design:` is empty in `AGENTS.md`), so the tokens below are the design system. A Figma file or design system named in `00-brief.md` wins over them. For `designer`: while no such file exists these tokens **are** the design system, so `frontend-design`'s palette, type and icon suggestions do not apply here (take only its layout-hierarchy advice for a new brand-facing screen), and an element without a token goes under `Open questions`, not to a new color.

## 1. Identity (read from the code)

- Customer app, Lao + English, ticketing. **Dark only** (`themeMode: dark`, `useMaterial3: false`, `primaryColor: AppColors.darkBlueColor`). Do not add a light theme unless the task says so.
- Font: `FontFamily.defagoNotoSansLao` (Regular and Bold). It is the theme font; do not set `fontFamily` per widget.
- Primary accent: `AppColors.freshGreenColor` (actions, selected tab, picker accents). Surfaces: `darkBlueColor` (page/dialog background), `blueColor` (cards).

## 2. Tokens (use the name, never the hex)

| Role | Token |
|---|---|
| page / dialog background | `AppColors.darkBlueColor` |
| card surface | `AppColors.blueColor` |
| accent / primary action | `AppColors.freshGreenColor` (text on it: `AppColors.blackColor`) |
| text on dark | `AppColors.whiteColor`; secondary `greyTextFieldColor` |
| border / divider | `borderColor`, `greyTextFieldBorderColor` |
| error | `errorColor`; warning `lightWarningColor`, `orangeColor` |
| info | `lightBlueColor` |

A token that does not exist is added once to `lib/src/config/app_colors.dart` with a role name, then used. Text styles come from `Theme.of(context).textTheme` (new code does not use `Get.textTheme`). App bar and tab styles live in the theme class under `config/` (`*_text_theme.dart`).

## 3. Sizing and responsive

- `flutter_screenutil` (`.w`, `.h`, `.sp`, `.r`) is used across the app. Existing screens keep it; a new widget may use it for spacing, but **text uses the theme style and the system text scale**, not a fixed `.sp` that fights it. Keep every text container able to grow (no fixed height around text).
- The app is portrait-only on mobile and constrained to a 500 px column on web/desktop (`main_*.dart`). Design for 360–430 wide phones; verify 320 does not overflow.
- Lists: `ListView.builder` / `infinite_scroll_pagination`; never a `Column` of unbounded items. Large screens: `SafeArea`, `LayoutBuilder` only when a layout truly changes.
- Layout problems: `flutter-fix-layout-issues`; adaptive layout: `flutter-build-responsive-layout` (upstream).
- **Overrides of upstream:** `flutter-build-responsive-layout` says not to lock the orientation and not to branch on hardware type. This app deliberately locks portrait on mobile, constrains web/desktop to a 500 px column, and uses `flutter_screenutil` plus `responsive_framework` (`main_*.dart`): keep all three; follow the upstream skill only for how to build an adaptive widget.

## 4. Shared widgets (reuse before writing a new one)

`shared/widgets`: the raised and outline button tiles in `shared/widgets/<brand>_button/`, `button_widget`, `text_field_tile`, `phone_text_field_tile`, `dropdown_field_list`, `app_bar_widget`, `event_app_bar_tile`, `image_container`, `non_image_url_container`, `shimmer/shimmer_loading`, `layouts/{header,content,footer,card}_container`, `icon_button_tile`, `<brand>_list_tile`. Dialogs/toasts: `DialogHelper.of(context)`, `ToastHelper.of(context)` (called from a `BlocListener`).

Before creating a widget, search `shared/widgets` and the nearest similar feature; a widget needed by 2+ features moves to `shared/widgets`.

## 5. Assets

- Images and icons are declared in `pubspec.yaml` and used through the generated `Assets` class (`Assets.images.emptyState.image()`, SVG icons through `flutter_svg` integration). Never a string path.
- Add the file, run `make gen`, commit `lib/gen/*`. SVG for icons; PNG for photos/illustrations. Network images: `cached_network_image` via `ImageContainer`.

## 6. Strings (i18n, transition)

- Every visible string is a key in **both** `assets/langs/lo_LA.json` and `assets/langs/en_US.json`, used as `'key'.tr` in pages/widgets only. Keys are `snake_case`; a new error key ends `_err_msg` (older keys also use `_err_mssg` and `_error_msg`; do not rename them). Add a key to both files in the same change: the two files already differ by a few keys.
- Lao text: write yourself only a one-to-three common-word label; every sentence waits for a Lao reader. In a spec its `lo` cell is `TBD [native review]`; in `lo_LA.json` the value is the English text, never `TBD` or empty, and the key is listed under `Awaiting Lao text` in the done file until the reviewed text replaces it.
- Numbers, dates, money: use `intl` formatters from `core/utils`; never string concatenation.
- When i18n migrates to `gen-l10n`, this section is replaced; do not start it unasked.

## 7. States of every screen

Initial/loading (shimmer or progress), empty (illustration + text), error (message + retry), success; add no-permission when roles differ. The sealed state of `flutter-app-state` makes each one a class; draw all of them.

## 8. Accessibility and responsive: `ui-design` mapped to Flutter

`ui-design` `references/accessibility.md` and `responsive.md` are written for the web. In this app apply them like this and write the spec lines in these terms:

| ui-design rule | Flutter |
|---|---|
| control has an accessible name | `Semantics(label: ..., button: true)` or `tooltip`/`semanticLabel`; icon-only buttons always; the label is an i18n key |
| decorative image | `ExcludeSemantics` or `Image(semanticLabel: null, excludeFromSemantics: true)` |
| touch target ≥ 44×44 (never < 24) | at least `kMinInteractiveDimension` (48); `InkWell` inside `SizedBox`/`ConstrainedBox` when the visual is smaller |
| text resizes to 200% | do not fix text container heights; test with `MediaQuery.textScalerOf` set to 2.0 |
| contrast 4.5:1 text / 3:1 large and icons | check with `textContrastGuideline` (`flutter-app-testing`); the greys on `darkBlueColor` are the usual offenders |
| status not by color alone | icon or text beside the color |
| focus visible, keyboard order | `FocusTraversalGroup`, default focus styles kept (web/desktop only) |
| no hover-only actions | mobile has no hover; web build must not hide actions in `onHover` |
| reduced motion | read `MediaQuery.disableAnimationsOf(context)`; custom animations use `Duration.zero` or a fade when true |
| responsive widths 320 / 390 | `LayoutBuilder` + no horizontal overflow at 320 |
| bottom bar leaves room for last row | `SafeArea` + bottom padding equal to the bar height |
| motion only on transform/opacity | `AnimatedOpacity`, `FadeTransition`, `SlideTransition`; avoid animating layout size in lists |

`ui-audit` and `motion-audit` run in a browser and do **not** apply to this app; use `flutter-app-testing` and the simulator.
