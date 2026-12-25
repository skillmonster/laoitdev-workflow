---
name: flutter-app-architecture
description: "Project structure and Clean Architecture for the Flutter base: feature-first folders (data, domain, presentation), the dependency rule, entity vs model with a mapper, datasource, repository, usecase, Result and Failure, the Dio data layer and its single connectivity guard, plus the six OOP rules every class must follow. Use when creating a feature or any file under lib/src, adding an API call, deciding where a class or helper belongs, naming a file, or reviewing layering. Read flutter-app-standard first. For blocs, DI and pages use flutter-app-state."
---

# Architecture and project structure

Read `flutter-app-standard` first. This skill owns folder layout, the layer rules, the data layer and the OOP rules.

## 1. Layout

```
lib/
  main_dev.dart main_sit.dart main_prod.dart   # entrypoints (flavors)
  env_config.dart                              # Environment (--dart-define)
  injection.dart                               # dp (get_it) + dpInit()
  gen/                                         # generated: never edit
  src/
    config/        # AppColors, theme, language loading
    constants/     # keys and fixed strings (StorageKey, ...)
    core/          # no feature knowledge: error/, network/, usecase/, services/, utils/, enum/, routing/, extentions/
    shared/        # used by 2+ features: entities/, models/, widgets/, data/, domain/
    routes/        # pages.dart, paths.dart, routes.dart (GetPage, transition)
    features/<feature>/
      <feature>_injection.dart
      data/        datasources/  models/  repositories/
      domain/      entities/  repositories/  usecases/
      presentation/ bloc/  pages/  widgets/
```

- A feature is `snake_case`. The folder is `presentation` (not `presentations`). Sub-screens of a flow go in `pages/<flow>/` and `widgets/<flow>/`.
- A page file holds only its page class (and that page's `State` class). Every other widget class the page needs goes to `presentation/widgets/`, one widget per file, so `widgets/` exists as soon as a page has a widget of its own.
- A private method that returns a widget (`Widget _buildHeader()`) is allowed only for a small piece used once in that page: about 10 lines or fewer, no state or bloc of its own. A section, card, list item, or anything that needs `const`, its own `BuildContext` or a widget test becomes a widget class in `presentation/widgets/`.
- Used by **one** feature: keep it in that feature. Used by **two or more**: move it to `shared/` first. A feature never imports another feature's folder (the only exception is a G7 case that the plan accepted in a task's `reuse:` line).
- `core/` knows nothing about a feature. `shared/` may be used by every feature but depends on none.

## 2. Dependency rule

`presentation → domain ← data`. Domain is pure Dart.

| Layer | May import | Must not import |
|---|---|---|
| `domain` | `dart:*`, `equatable`, `multiple_result`, `core/error`, `core/usecase`, `shared/domain` | `flutter`, `dio`, `get`, `get_it`, any `data` or `presentation` file |
| `data` | `domain`, `dio`, `core/network`, `core/error` | `flutter` widgets, `get`, any `presentation` file |
| `presentation` | `domain`, `flutter`, `flutter_bloc`, `get_it` (only in a page's `BlocProvider.create`), `shared/widgets` | `data` (no repository impl, no datasource, no model) |
| `<feature>_injection.dart` (feature root, the only file that sees every layer) | its feature's `data`, `domain` and `presentation/bloc` classes, `get_it`, `core/` | widgets, pages |

This table is the **target**. Some legacy files in `core/` and `data/` break it (G10 in `flutter-app-standard`; `domain/` is clean): do not copy them and do not add new ones.

## 3. Data flow (one request)

`Page → Cubit/Bloc → UseCase → Repository (abstract, domain) → RepositoryImpl (data) → RemoteDataSource → Dio`.
The datasource returns **Models** (JSON shape); the repository maps them to **Entities** and returns `Result<Entity, Failure>`. The bloc sees only entities and failures.

## 4. Entity and Model

- **Entity** (`domain/entities/x_entity.dart`): immutable, `final` fields, `extends Equatable`. A field is non-null when the API always sends it; nullable only when the API can omit it (say why in a comment).
- **Model** (`data/models/x_model.dart`): `fromJson`, optional `toJson`, and `XEntity toEntity()`. A Model does **not** extend its Entity.
- Mapping lives in the Model (`toEntity`) or a `mapper` file next to it, never in the repository body and never in the widget.
- Shape shared by 2+ features: both files in `shared/entities` and `shared/models`.

```dart
class CategoryModel {
  const CategoryModel({required this.id, required this.name, this.image});
  factory CategoryModel.fromJson(Map<String, dynamic> json) => CategoryModel(
        id: json['id'] as String,
        name: json['name'] as String,
        image: json['image'] as String?,
      );
  final String id;
  final String name;
  final String? image;
  CategoryEntity toEntity() => CategoryEntity(id: id, name: name, image: image);
}
```

## 5. Datasource, repository, usecase

- **Datasource**: `abstract class XRemoteDataSource` + `XRemoteDataSourceImpl(this._dio)`. It only calls Dio, parses JSON into Models and **lets errors propagate** (no `try { } catch (e) { rethrow; }`). Paths come from `ApiPath`.
- **Repository**: `abstract class XRepository` in `domain/repositories`, `XRepositoryImpl` in `data/repositories`. Every method returns `Future<Result<T, Failure>>` and runs its call through the one guard below.
- **UseCase**: one class per action, `call()` only, `implements` the base of `core/usecase` (`NoParam<T>` or `UseCase<T, P>`, as the app does today). Name `VerbNounUseCase`, file `verb_noun_usecase.dart`. Several parameters → one small params class.

### The single guard (target; create once in `core/network`, never copy the check per method; 26 legacy files repeat it today)

```dart
class RequestGuard {
  const RequestGuard(this._network);
  final NetworkInfo _network;

  Future<Result<T, Failure>> call<T>(Future<T> Function() request) async {
    if (!await _network.isConnected) return Error(NetworkFailure());
    try {
      return Success(await request());
    } on DioException catch (e) {
      return Error(ApiFailure(e));
    } catch (e) {
      return Error(UnHandleFailure(e));
    }
  }
}
```
`NetworkInfo` is an abstract class (`Future<bool> get isConnected`) with an impl wrapping `InternetConnectionChecker`; the impl probes only on Android and iOS, exactly like the legacy inline check, and answers `true` elsewhere. The final `catch` also catches `Error`s on purpose: this guard is the one allowed broad catch, because it must never throw into a bloc. `RequestGuard` is a small final helper injected as the concrete class (like `Dio`); tests give it a fake `NetworkInfo`. Both are registered in get_it and **injected** into each `XRepositoryImpl(this._remote, this._guard)`. A repository method becomes
`=> _guard(() async => (await _remote.fetch()).map((m) => m.toEntity()).toList());`.

## 6. Errors

- `Failure` (in `core/error`) carries a `messageKey` (a translation key, no `.tr`) and a real `reason`. The presentation layer translates the key. (Legacy `Failure` still has `message`: see `flutter-app-standard` G1.)
- Map API reasons to `Failure` subclasses in **one** place (`ApiFailure`). A feature never switches on raw API codes.

### API errors

The Go API answers in one of two standards (`Response:` in `AGENTS.md`): `classic` (`{"code": "CONFLICT", "message": "<sentence>"}`) or `coded` (`{"code": "4090101", "message": "USER_EMAIL_ALREADY_EXISTS", "detail": "<sentence>"}`). A 422 has `errors: [{field, tag, message}]` in both. `ApiFailure` reads them; nothing else does (the listing was run with stand-ins for Dio and `Failure`, not in an app).

```dart
class ApiFailure extends Failure {
  ApiFailure(DioException e) : this._(e.response?.statusCode ?? 503, e.response?.data);

  ApiFailure._(this.status, Object? data)
      : code = _text(data, 'code'),
        sentence = status >= 500
            ? ''
            : _text(data, RegExp(r'^\d{7}$').hasMatch(_text(data, 'code')) ? 'detail' : 'message'),
        fields = data is Map && data['errors'] is List
            ? [for (final f in data['errors'] as List) if (f is Map) (field: '${f['field']}', tag: '${f['tag']}', message: '${f['message']}')]
            : const [];

  final int status;
  final String code; // CONFLICT, or 4090101
  final String sentence; // safe to show when messageKey has no translation
  final List<({String field, String tag, String message})> fields;

  static String _text(Object? data, String key) =>
      data is Map && data[key] is String ? data[key] as String : '';

  /// A standard answer (a 5xx, or a coded number that ends in 00) is translated by its HTTP status.
  @override
  String get messageKey => status >= 500 || code.isEmpty || RegExp(r'^\d{5}00$').hasMatch(code)
      ? 'errors.http.$status'
      : 'common.errors.$code';
}
```

On `Response: external` (an API somebody else designed) only the private constructor changes: it reads their shape, written from real answers (`frontend-i18n` `references/api-external.md`, sections 1 and 3). When that API answers 200 with an error in the body, a Dio interceptor rejects the response with a `DioException` before the datasource sees it.

The page shows the translation of `messageKey`; when the key does not exist it shows `sentence`, on `coded` with the code behind it, never the raw `message`. A field error is `errors.field.<tag>` under its input. Every business code (it ends in `01` to `99`) has a text in every language, added in the change that adds the code.

- Never put SQL/HTTP details or stack traces in a user message.

## 7. API calls

- Two clients through `ApiClient`: `publicClient` and `authorizedClient` (adds `AuthInterceptor`). Register each **once** in get_it with `instanceName: 'public'` / `'authorized'` (`flutter-app-state` §5) and inject the `Dio`.
- **Session.** `AuthSession` (`core/services/auth_session.dart`) is the interface for the signed-in state: `String? get accessToken; bool get isLoggedIn; void clear();`. `AppServiceAuthSession(AppService)` wraps the legacy singleton and is registered in get_it. It is a wrapper only: `AuthInterceptor` and the other `AppService()` callers keep working and move to `AuthSession` in their own tasks (G6). New code asks for `AuthSession`, never `AppService()`.
- Timeouts, base URL and versions come from `ApiConfig`/`ApiPath`/`Environment`.
- Never log tokens or full bodies outside `kDebugMode`.

## 8. OOP rules (every class)

1. **Depend on abstractions.** Upper layers name `XRepository`, never `XRepositoryImpl`; a bloc receives usecases, a usecase receives a repository interface, a repository impl receives a datasource interface.
2. **Substitutable subclasses.** A subclass honors its parent's contract: no `throw UnimplementedError`, no member that crashes. If a subclass cannot implement it, the member does not belong to the parent.
3. **Composition first.** `extends` only for a real "is-a" inside one layer (a `Failure` subtype). Never `Model extends Entity`, never extend across layers.
4. **No static or singleton for anything a test must replace** (network, storage, clock, session, dialogs). Receive it through the constructor; register it in get_it (the session is `AuthSession`, §7).
5. **One reason to change.** A bloc holds state and calls usecases; it does not show dialogs, navigate, format text or build widgets. A repository does not decide UI.
6. **Constructor injection, `final` fields.** No setter that swaps a dependency, no `late` field filled later by another class.

```dart
// WRONG: concrete dependency, static singleton, UI call inside the logic class
class FollowingCtrl extends GetxController {
  final repo = FollowingRepositoryImpl(...);              // rule 1
  void load() { if (AppService().accessToken == null) {}  // rule 4
    DialogHelper.of(Get.overlayContext!).showErrorDialog(); } // rule 5
}
// RIGHT
class FollowingEventCubit extends Cubit<FollowingEventState> {
  FollowingEventCubit(this._fetchFollowing) : super(const FollowingEventInitial());
  final FetchFollowingUseCase _fetchFollowing;
}
```

## 9. Where does this go?

| It is | Put it in |
|---|---|
| a screen's logic and state | `features/<f>/presentation/bloc` |
| a widget used only by one screen (never a second class in the page file, never a `_buildX()` method longer than about 10 lines) | `features/<f>/presentation/widgets` |
| a widget used by 2+ features | `shared/widgets` |
| an entity/model used by 2+ features | `shared/entities` + `shared/models` |
| a pure helper (format, validate) | `core/utils` |
| an external capability (biometric, push, deeplink) | `core/services/<name>/` as its own mini feature (data/domain) |
| a key or fixed string | `constants/` |
