---
name: flutter-app-standard
description: "Read-FIRST hub for any work in a Flutter app built on the Flutter base standard (feature-first Clean Architecture, flutter_bloc + get_it, Dio, multiple_result). Use before writing or reviewing ANY Flutter/Dart code in this app: a new feature, screen, bloc/cubit, repository, API call, widget, test, or when asked 'where does this go', 'what is our standard', 'which state management', 'how do we structure this'. Owns the stack declaration, the order of authority, the dispatch table to the other flutter-app-* skills, the new-feature and review checklists, which upstream flutter-*/dart-* skills apply or are overridden, the temporary GetX transition rules, and the known gaps of the legacy code."
---

# Flutter app standard (base)

This skill owns **no** pattern code. It tells you which rules win, which skill holds each rule, and what to check before you stop. Each rule lives in exactly one skill; the others link here or there instead of repeating it.

## 1. Order of authority (higher wins)

1. The user's request and `conventions:` in `AGENTS.md`.
2. Installed versions: `pubspec.yaml` and `pubspec.lock`. A skill that names a version the project does not have is **unverified**: check the installed package's API before copying its code, and report it as a version gap.
3. The `flutter-app-*` skills (this set).
4. Upstream skills `flutter-*` and `dart-*` that sit beside this one (section 4).

## 2. Stack (target) and where the code is today

| Concern | Target (write new code like this) | Legacy still in the app |
|---|---|---|
| State | `flutter_bloc` (Cubit by default) | `GetxController`, `.obs`, `Obx` |
| DI | `get_it` (instance `dp` in `lib/injection.dart`) | `Bindings` + `Get.find` |
| Errors | `multiple_result` `Result<T, Failure>` | same (keep) |
| HTTP | `dio` through `ApiClient` | same (keep) |
| Routing | `GetPage` (**transition**, see 3) | same |
| i18n | `assets/langs/{lo_LA,en_US}.json` with `.tr` (**transition**) | same |
| Config | `--dart-define` through `Environment` | same |
| Assets/fonts | `flutter_gen` (`Assets.*`, `FontFamily.*`) | same |

Detect the stack from `pubspec.yaml`. `flutter_bloc` present = this standard applies in full. `flutter_bloc` absent (today's state of this app) = not migrated yet: the first task of the first plan is the bootstrap task of `/plan-mobile` step 3 (adds `flutter_bloc`, `bloc_test`, `mocktail`, `mockito`, a `test/` folder with one smoke test, and the `Dio`/`NetworkInfo`/`RequestGuard`/`AuthSession` registrations). Until it lands, do not add a `GetxController` for new work; ask.

## 3. GetX transition (temporary rules, one place)

State and DI move to bloc and get_it first; routing and i18n stay on GetX until they are migrated in their own task. While `get` is in `pubspec.yaml`:

- `Get.*` and `.tr` may appear **only in `presentation/pages` and `presentation/widgets`** (and the router files). Never in `bloc/`, `domain/`, `data/`, `core/`.
- Route arguments, navigation, dialogs and toasts: the page reads and reacts, the bloc never does (rules in `flutter-app-state` §3–4).
- A page is registered with `GetPage(page: ...)`; the page widget creates its own `BlocProvider`. New code adds **no** `Bindings` class.
- Do not convert a legacy controller unless the task says so. Never mix a controller and a bloc in one screen.

## 4. Upstream skills installed beside this set

| Upstream skill | Status |
|---|---|
| `flutter-apply-architecture-best-practices` | **Not shipped in this plugin.** It teaches MVVM with `ChangeNotifier` and `data/domain/ui` folders by type, which contradicts this set. Use `flutter-app-architecture` and `flutter-app-state`. |
| `flutter-use-http-package` | **Not shipped in this plugin.** We use `dio` (`flutter-app-architecture`, data layer); the Android `INTERNET` permission is already in the app. |
| `flutter-setup-localization`, `flutter-setup-declarative-routing` | **Not shipped in this plugin until the migration.** They become the target when i18n and routing migrate (`gen-l10n`, `go_router`): add them to this plugin's `skills/` in that task. Do not follow them now. |
| `flutter-implement-json-serialization` | **Model workflow only** (`fromJson`, and `toJson` only when the app sends the model). Ignore its "fetching" workflow and the `http` package: requests go through Dio and errors through `RequestGuard` to `Failure` (`flutter-app-architecture`). Use `compute()` only for large payloads. |
| `flutter-add-widget-test`, `dart-generate-test-mocks`, `dart-add-unit-test`, `dart-collect-coverage` | Apply with the command overrides in `flutter-app-testing` §1 (their `dart test`, `dart pub`, `package:test` and `coverage:test_with_coverage` become the Flutter commands). |
| `flutter-build-responsive-layout`, `flutter-fix-layout-issues` | Apply, except where `flutter-app-ui` §3 overrides them (portrait lock, 500 px web column, `flutter_screenutil`). `flutter-fix-layout-issues` mentions MCP tools in its description only: work from the analyzer and the error text instead. |
| `flutter-add-widget-preview` | Optional. Only for a widget with no plugin, `dart:io` or `.tr` dependency (previews run on the web). |
| `flutter-add-integration-test`, `dart-fix-runtime-errors`, `dart-run-static-analysis` | Their MCP tools (`launch_app`, `get_runtime_errors`, `analyze_files`, `dart_fix`, `hot_reload`) are **not configured**: use the CLI (`flutter analyze`, `flutter test`). Integration tests only when the task asks, with entrypoint `lib/main_dev.dart`. Never run `dart fix --apply`, `dart format .` or add strict analyzer flags over the whole repo unless the task says so (461 legacy files; G9). |
| `dart-use-pattern-matching`, `dart-resolve-package-conflicts`, `dart-write-documentation`, `dart-use-path-package` | Apply as Dart guidance. |
| `dart-use-primary-constructors`, `dart-use-doc-examples`, `dart-build-cli-app`, `dart-setup-ffi-assets`, `dart-use-ffigen`, `dart-migrate-to-checks-package` | **Not shipped in this plugin.** Not relevant to this app (primary constructors need Dart 3.13; `pubspec.yaml` allows `>=3.0.0` and the lock resolves `>=3.9`; the rest are for CLIs, FFI, `package:checks` and library docs). Move one back if a task needs it. |

## 5. Dispatch table

| Task | Read |
|---|---|
| New feature, folder, layer, repository, usecase, API call, model | `flutter-app-architecture` |
| Bloc/Cubit, state class, page wiring, DI, dialogs, navigation | `flutter-app-state` |
| Screen look, theme, colors, widgets, assets, strings, accessibility, responsive | `flutter-app-ui` (and `ui-design`, `ux-heuristics` when a spec exists) |
| Tests, mocks, verification | `flutter-app-testing` |

## 6. Conventions that apply everywhere

- File names `snake_case.dart`; one public class per file; suffixes: `_page`, `_cubit`/`_bloc`, `_state`, `_event`, `_usecase`, `_repository`, `_repository_impl`, `_remote_data_source`, `_model`, `_entity`.
- Imports: relative inside the same feature; `package:<app_name>/src/...` to reach `core/`, `shared/` or `config/`. A feature never imports another feature (move the shared thing to `shared/`; the one accepted exception is G7). Most legacy files use relative imports: new code follows this rule, old files are not rewritten.
- Always `const` where possible, `final` fields, trailing commas, no `print` (use `debugPrint` guarded by `kDebugMode`).
- Strings the user sees are keys in both `lo_LA.json` and `en_US.json`; never a literal.
- Colors, text styles and spacing come from `AppColors` / the theme, never hex in a widget.
- Config values come from `Environment` (`--dart-define`); no secret or URL literal in code. `app.sh <cmd> <flavor>` loads `config/<flavor>.env` (kept out of git).
- Codegen: `make gen` is the one command (`build_runner` for `freezed`/`json_serializable`/mocks and `flutter_gen` assets; `gen.sh assets` runs the same builder without conflict handling). Never edit `*.g.dart`, `*.freezed.dart`, `*.mocks.dart`, `lib/gen/*`.
- The only package-manager rule for tools is the user's: use `bun` for JS tooling; Flutter uses `flutter pub`.

## 7. New-feature checklist (in this order)

- [ ] Feature folder and layers per `flutter-app-architecture` (name is `snake_case`, folder `presentation`, never `presentations`).
- [ ] Entity (domain) → Model + mapper (data) → datasource → repository → usecase(s).
- [ ] Register in `<feature>_injection.dart` and call it from `dpInit()` (`flutter-app-state`).
- [ ] State classes, then the Cubit/Bloc, then the page with its `BlocProvider`.
- [ ] Every state shown: initial, loading, empty, error, success (and no-permission when roles differ).
- [ ] i18n keys added to both language files.
- [ ] Tests promised by the task (`flutter-app-testing`).
- [ ] `make verify` shows no new failures against the baseline: the `flutter analyze` issue count and the pass/fail of each test, recorded in the plan header by `/plan-mobile` step 7b (`flutter-app-testing` §7).

## 8. Review checklist (what a reviewer checks)

| Area | Check |
|---|---|
| State management | the rules of `flutter-app-state` §2–5 (usecases-only constructor, sealed `Equatable` states, `isClosed` after `await`, `registerFactory`); no `Get.*` outside pages and widgets; no business logic in widgets. |
| Standard | naming, imports, no hex, no literals, both language files, no `print`. |
| Project structure | files live in the layer and feature folder the architecture skill names; nothing imported from another feature's folder (except a G7 exception the plan accepted). A page file has no widget class besides the page and its `State`, and no `_buildX()` method longer than about 10 lines; those live in `presentation/widgets/`. |
| Architecture | `presentation → domain ← data`; domain has no Flutter, Dio or Get import; the OOP rules in `flutter-app-architecture` hold. |
| Errors | every repository method returns `Result`; failures show through a `BlocListener`, not a raw dialog from a bloc. |
| Testing | the `tests:` promise is kept; new bloc has `blocTest` cases for success, empty and failure. |
| Security and config | no token, key or URL in code or logs; `flutter_secure_storage` for secrets, `shared_preferences` only for non-secret settings. |
| Performance | `buildWhen` or `BlocSelector` when a builder contains a list or more than about 15 widgets and only part of the state changes; `ListView.builder` for lists; images through `cached_network_image`. |

## 9. Known gaps in the legacy code (do not copy, do not "fix" unasked)

Report these when a task touches them; fix only when the task says so.

- **G1** `Failure` subclasses call `.tr` in `message` and 28 of them `throw UnimplementedError()` in `reason`. Target: `messageKey` (a plain key) and a real `reason`; the page translates.
- **G2** Every repository method repeats the connectivity check. Target: one guard helper (`flutter-app-architecture`).
- **G3** Bindings build repositories by hand and call `ApiClient.authorizedClient` (a new `Dio` each time). Target: one `Dio` per client registered in get_it.
- **G4** Controllers call dialogs through `Get.overlayContext!`.
- **G5** `Model extends Entity` with every field nullable. Target: a mapper and entities that state which fields are required.
- **G6** Static and singleton access (`AppService()` with about 80 call sites including `AuthInterceptor`, `ToastHelper()`, `Environment`) cannot be mocked. New code receives such things through get_it; for the session that is `AuthSession` (`flutter-app-architecture` §7), a wrapper first, and moving the old callers is its own task.
- **G7** A feature imports another feature's controller (`following` → `event_details`). Move shared things to `shared/`.
- **G8** `print` in bindings; folder typo `presentations` in `event_details` and `queuing`; `gen.sh locale` calls `easy_localization`, which is not a dependency.
- **G9** No `test/` folder (the bootstrap task adds it); lints are the `flutter_lints` default only.
- **G10** The layer table in `flutter-app-architecture` §2 is the target. Today about 20 files in `core/` import `flutter` or `get` (8 of them use `.tr`: `Failure`, `DialogHelper`, `ToastHelper`), `core/utils` imports a `features/main` entity, and about 30 files in `features/*/data` and `shared/data` import `flutter/foundation` (a few import Material widgets); `domain/` and the entities and models are clean. Do not copy these; do not add new ones; fix only when the task says so.

## 10. Parallel work (the one owner of these rules)

Tasks run one after another by default. `/plan-mobile` may put tasks in a `Parallel:` group (header line) so the orchestrator launches several `mobile` agents at once. A group is allowed only when all of these hold:

1. No path appears in the `files:` of two tasks of the group.
2. **Hot files** are shared by every feature, so two tasks that both list one of them never share a group: `lib/injection.dart`, `lib/src/routes/pages.dart`, `paths.dart`, `routes.dart`, `assets/langs/lo_LA.json`, `assets/langs/en_US.json`, `pubspec.yaml` and `pubspec.lock`, `Makefile`, `analysis_options.yaml`, and anything generated (`lib/gen/*`, `*.g.dart`, `*.freezed.dart`, `*.mocks.dart`).
3. No task of the group needs codegen (`freezed`, `json_serializable`, mockito mocks) or lists `pubspec.yaml`: `build_runner` and `flutter pub get` write shared files and are run once, not in parallel.
4. No task uses something another task of the group creates (`reuse: new`, `inputs:`), and the bootstrap task is in no group.
5. A task in a group verifies only its own files: `flutter analyze <its files>` and `flutter test <its test files>`. The orchestrator runs `make gen` (if needed) and `make verify` **once after the group**, compares with the baseline, and sends a failure back to the task that owns the file.

A task that breaks rule 2 or 3 is not wrong, it just runs alone, after or before the others. Git worktrees for each agent are optional; the hot-file rule still decides which tasks can be merged without conflict. (Concurrent `flutter` commands in one project folder wait on each other or clash: written from general knowledge of the tool, not tested here.)
