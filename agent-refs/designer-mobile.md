# Designer: mobile role (Flutter) rules

Read when the frontend role is a Flutter app (a repo with a `pubspec.yaml`). These replace the web wording of `designer.md` for that role.

Also read `flutter-app-ui` when the task's `skills:` lists it: it is the app's theme skill (tokens, shared widgets, assets, and the Flutter mapping of the accessibility and responsive rules), and the `Accessibility:` and `Responsive:` lines are written in its terms.

1m. For a mobile role (Flutter) a Resolved stack that `/plan-contract` or `/plan-mobile` wrote from `pubspec.yaml` is used as written; if it is missing, read `pubspec.yaml` and `pubspec.lock` (never `package.json`) and write the block with the fields Flutter and Dart constraint, state (`flutter_bloc`), `get_it`, `dio`, `get` (transition only) and `flutter_screenutil`, in place of the web fields above.

3cm. For a mobile role (Flutter) `Icons:` names an `Assets.icons.<name>` (SVG under `assets/icons`) or a Material `Icons.<name>`, `Visual:` uses `AppColors` token names and widgets of `shared/widgets`, `Elements:` maps to an existing widget, and wherever this file says lucide-react, MUI, `components` or a theme file it means the Flutter equivalent in `flutter-app-ui`.
