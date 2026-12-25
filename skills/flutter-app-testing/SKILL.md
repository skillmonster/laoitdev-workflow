---
name: flutter-app-testing
description: "Testing and verification standard for the Flutter base: the test/ folder layout, what to test per layer, usecase, repository and Cubit tests with mockito and bloc_test, widget tests with MockCubit (mocktail), accessibility and text-scale checks with flutter_test guidelines, the Flutter replacements for the dart test commands of upstream skills, the verify commands (make analyze, make test, make coverage), the baseline definition, and how to check a screen in the iOS simulator. Use when you write or review tests, promise a tests: line in a plan, or decide how to verify a Flutter change. Read flutter-app-standard first. Replaces ui-audit and motion-audit, which only work on web pages."
---

# Testing and verification

Read `flutter-app-standard` first. The app has **no `test/` folder today** (gap G9). The bootstrap task of `/plan-mobile` creates it with one smoke test so `flutter test` can pass; every later task that adds logic adds the tests it promises.

## 1. Setup and command overrides

Versions (the one place they are listed; the bootstrap task adds them and lists `pubspec.yaml` in its `files:`): `dependencies`: `flutter_bloc ^9`. `dev_dependencies`: `bloc_test ^10`, `mocktail ^1` (declared explicitly because `MockCubit` extends it), `mockito ^5.5.0`, plus `flutter_test` and `build_runner` (present).

- **mockito version:** `^5.5.0` is the newest that resolves with the analyzer 7.x that `freezed 3.2.0` locks. A newer mockito needs analyzer 8: do not add it until `freezed` and the analyzer are upgraded. Keep `multiple_result` at the locked 5.2.0 (5.3.0 needs Dart 3.10.8). Confirm with `flutter pub get` on first use.
- **One mock library per test file.** Unit tests (usecase, repository, cubit with `blocTest`) use **mockito** mocks of usecases and datasources. Widget tests use **mocktail** only (`MockCubit` from `bloc_test`). A file never imports both, so `when` and `verify` never clash.
- **Upstream commands become Flutter commands** (the upstream `dart-*` skills assume pure Dart):

| Upstream says | Here |
|---|---|
| `dart test`, `package:test/test.dart` | `flutter test`, `package:flutter_test/flutter_test.dart` |
| `dart pub add dev:x` | only when the task's `files:` lists `pubspec.yaml`: `flutter pub add --dev x` |
| `dart run build_runner build` | `make gen` |
| `dart run coverage:test_with_coverage` | `make coverage` (`flutter test --coverage`) |
| `dart pub get`, `outdated`, `upgrade`, `deps` | `flutter pub get`, `outdated`, `upgrade`, `deps`; change `pubspec.yaml` only when the task's `files:` lists it |

- **Mocking a `Result`.** `Result` is `sealed`, so a nice mock of a method returning `Future<Result<..>>` throws `MissingDummyValueError` at stubbing time unless a dummy is registered. Register one per result type in `setUpAll` (§4). (Read from the mockito source; confirm on first run.)
- A class with one member (a `NetworkInfo`) is faked by hand (`class _Net implements NetworkInfo`), not mocked.

## 2. Layout

`test/` mirrors `lib/src/`: `test/features/following/domain/usecases/unfollow_event_usecase_test.dart` tests `lib/src/features/following/domain/usecases/unfollow_event_usecase.dart` (same file name plus `_test`). Generated mocks sit next to the test (`*_test.mocks.dart`, committed, never edited by hand).

## 3. What to test per layer

| Layer | Test | Must cover |
|---|---|---|
| Model | unit | `fromJson` with a full and a minimal payload; `toEntity` |
| Repository impl | unit: real `RequestGuard` with a fake `NetworkInfo`, mocked datasource | success → `Success`; `DioException` → `ApiFailure` with the `code` and `messageKey` of the body (one business code, one 422, one 500); offline → `NetworkFailure` |
| UseCase | unit, only when it holds logic beyond forwarding | the logic's branches |
| Cubit/Bloc | `blocTest` with mockito mocks of the usecases | emitted state sequence for success, empty, failure; no emit after `close` |
| Page/widget | widget test with a `MockCubit` (mocktail) | each state draws (loading, empty, error, loaded); a tap calls the cubit method |
| Shared widget | widget test | renders, callbacks, accessibility guidelines (§6) |

Branching, looping and money logic always get tests. A task may say `none: <reason>` only for code with none of those.

## 4. Cubit test (mockito)

```dart
import 'package:bloc_test/bloc_test.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:mockito/annotations.dart';
import 'package:mockito/mockito.dart';
import 'package:multiple_result/multiple_result.dart';

@GenerateNiceMocks([
  MockSpec<FetchFollowingUseCase>(),
  MockSpec<FetchFollowingClosedEventUseCase>(),
  MockSpec<UnfollowUseCase>(),
])
import 'following_event_cubit_test.mocks.dart';

void main() {
  late MockFetchFollowingUseCase fetch;
  late MockFetchFollowingClosedEventUseCase fetchClosed;
  late MockUnfollowUseCase unfollow;

  setUpAll(() {
    // Result is sealed: mockito needs a dummy for each Future<Result<..>> it stubs
    provideDummy<Result<List<EventDetailEntity>, Failure>>(const Success([]));
  });

  setUp(() {
    fetch = MockFetchFollowingUseCase();
    fetchClosed = MockFetchFollowingClosedEventUseCase();
    unfollow = MockUnfollowUseCase();
  });

  FollowingEventCubit build() => FollowingEventCubit(
      fetchFollowing: fetch, fetchClosed: fetchClosed, unfollow: unfollow);

  blocTest<FollowingEventCubit, FollowingEventState>(
    'emits Loading then Loaded when both calls succeed',
    setUp: () {
      when(fetch.call()).thenAnswer((_) async =>
          Success<List<EventDetailEntity>, Failure>([eventFixture]));
      when(fetchClosed.call()).thenAnswer(
          (_) async => const Success<List<EventDetailEntity>, Failure>([]));
    },
    build: build,
    act: (c) => c.load(),
    expect: () => [
      const FollowingEventLoading(),
      FollowingEventLoaded(upcoming: [eventFixture], closed: const []),
    ],
  );
}
```

(`@GenerateNiceMocks` sits on the import of the generated file; stubs for `Future` use `thenAnswer`, never `thenReturn`; run `make gen` before the first test run.)

## 5. Widget test with a bloc (mocktail only)

```dart
import 'package:bloc_test/bloc_test.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:mocktail/mocktail.dart'; // for when(...) and verify(...) on the mock

class MockFollowingEventCubit extends MockCubit<FollowingEventState>
    implements FollowingEventCubit {}

// in the test
final cubit = MockFollowingEventCubit();
whenListen(cubit, Stream.value(state), initialState: state);
await tester.pumpWidget(MaterialApp(
  home: BlocProvider<FollowingEventCubit>.value(value: cubit, child: const FollowingEventView()),
));
```

- `MockCubit` and `whenListen` work with a mocktail mock, not with a mockito-generated one (§1). A widget-test file imports no mockito.
- Wrap in `MaterialApp` with the app theme and a 360×800 surface. `.tr` needs `GetMaterialApp` (transition) or a fake translations map; prefer testing the inner view (`FollowingEventView`) with keys.
- A page test never builds `dpInit()`; it injects what it needs. After a test that touched `dp`, call `await dp.reset()` in `tearDown`.

## 6. Accessibility and layout checks (replaces `ui-audit` for this app)

For each new screen or shared widget add one widget test. The app theme is built inline in `main_*.dart`; the first task that needs it in a test extracts it to `lib/src/config/app_theme.dart` (used by the main files and the tests). Until then use `ThemeData(useMaterial3: false, brightness: Brightness.dark)`.

```dart
testWidgets('meets accessibility and fits 320 at 2x text', (tester) async {
  final semantics = tester.ensureSemantics();
  tester.view.physicalSize = const Size(320, 640);
  tester.view.devicePixelRatio = 1;
  addTearDown(tester.view.resetPhysicalSize);
  addTearDown(tester.view.resetDevicePixelRatio);
  await tester.pumpWidget(MaterialApp(
    theme: appTheme,
    home: Builder(
      builder: (context) => MediaQuery(
        data: MediaQuery.of(context).copyWith(textScaler: const TextScaler.linear(2.0)),
        child: widgetUnderTest,
      ),
    ),
  ));
  await expectLater(tester, meetsGuideline(androidTapTargetGuideline));
  await expectLater(tester, meetsGuideline(labeledTapTargetGuideline));
  await expectLater(tester, meetsGuideline(textContrastGuideline));
  expect(tester.takeException(), isNull); // no RenderFlex overflow
  semantics.dispose();
});
```

(`copyWith` on the existing `MediaQueryData` keeps the 320 px size; replacing it with a fresh `MediaQueryData` would reset the size to zero.) A guideline a design knowingly breaks goes under `Open questions`, not deleted from the test.

## 7. Verify commands and baseline

| Command | Does |
|---|---|
| `make analyze` | `flutter analyze` |
| `make test` | `flutter test` |
| `make coverage` | `flutter test --coverage` |
| `make gen` | `dart run build_runner build --delete-conflicting-outputs` |
| `make verify` | runs `analyze` and `test` **both**, even when `analyze` reports issues (`make -k`); the exit code is non-zero when either fails, so compare each output with the baseline |

The role's `verify:` in `AGENTS.md` is `make verify`. **Baseline** = the issue count of `flutter analyze` plus the pass/fail of each test before the task starts. `/plan-mobile` step 7b records it in the plan header (`Baseline: not run (flutter not found)` when `flutter` is missing, and then `done-when` reads "the user runs `make verify`"). A task is green when `analyze` shows no issue that is not in the baseline and no test that passed before now fails. Failures present in the baseline are reported, not fixed.

## 8. Looking at the screen

No browser audit exists for Flutter. When a task adds or changes a screen, run it in the iOS simulator (`mcp__Claude_Code_iOS_Simulator__control`: `attach`, `launch`, `screenshot`) and record the screenshot paths under `docs/handoffs/<feature>/visual/`. The simulator tool has no text-size action, so large text is covered by the 2x test of §6; write `large text on a device: not checked`. Report `Motion: not checked by eye` and `Android: not checked` when that is the case. Never claim a screen matches a reference without a screenshot path or a measured value.
