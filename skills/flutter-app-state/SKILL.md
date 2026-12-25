---
name: flutter-app-state
description: "State management and dependency injection for the Flutter base: flutter_bloc (Cubit by default, Bloc for event streams), sealed Equatable states, BlocProvider/BlocBuilder/BlocListener wiring in pages, get_it registration per feature, showing dialogs/toasts/navigation from a listener, and the rules while GetX routing is still in the app. Use whenever you write or review a Cubit, Bloc, state class, page that reads state, a get_it registration, or when asked 'where does this state live', 'how do I show an error', 'how do I pass route arguments', or when you see GetxController, .obs, Obx or Bindings in code you are about to copy. Read flutter-app-standard first."
---

# State management (flutter_bloc) and DI (get_it)

Read `flutter-app-standard` first (it holds the transition rules for `Get.*`). Layout and layer rules are in `flutter-app-architecture`. Target versions: `flutter_bloc ^9`, `bloc_test` for tests. Check the installed major in `pubspec.lock` first.

## 1. Cubit or Bloc

| Use | When |
|---|---|
| **Cubit** (default) | the screen calls methods: load, refresh, submit, toggle |
| **Bloc** | you need event transformation: debounce a search, restartable/droppable taps, pagination that ignores overlapping loads |

One screen = one Cubit/Bloc. A flow of several screens that share a draft (booking) = one Cubit at the flow's root route, passed down with `BlocProvider.value`. State needed by the whole app (session, language) = one Cubit in the root `MultiBlocProvider`; everything else is created by its page.

Not state: a text field's text, a tab index, an animation → `StatefulWidget`/controllers. Server data is **not cached in a global cubit**; each screen loads what it needs through a usecase.

## 2. State classes

Sealed, immutable, `Equatable`. One class per situation the screen can be in; no `isLoading` + `error` + `data` flags that can contradict each other.

```dart
// presentation/bloc/following_event_state.dart
part of 'following_event_cubit.dart';

sealed class FollowingEventState extends Equatable {
  const FollowingEventState();
  @override
  List<Object?> get props => const [];
}

final class FollowingEventInitial extends FollowingEventState {
  const FollowingEventInitial();
}

final class FollowingEventLoading extends FollowingEventState {
  const FollowingEventLoading();
}

final class FollowingEventEmpty extends FollowingEventState {
  const FollowingEventEmpty();
}

final class FollowingEventLoaded extends FollowingEventState {
  const FollowingEventLoaded({required this.upcoming, required this.closed});
  final List<EventDetailEntity> upcoming;
  final List<EventDetailEntity> closed;
  @override
  List<Object?> get props => [upcoming, closed];
}

final class FollowingEventFailure extends FollowingEventState {
  const FollowingEventFailure(this.failure);
  final Failure failure;
  @override
  List<Object?> get props => [failure];
}
```

Rules: lists in state are never mutated in place (`[...old]`, `where`); a screen with several independent parts uses `copyWith` on one `Loaded` state or several small cubits, not many nullable fields.

## 3. The Cubit

```dart
// presentation/bloc/following_event_cubit.dart
part 'following_event_state.dart';

class FollowingEventCubit extends Cubit<FollowingEventState> {
  FollowingEventCubit({
    required FetchFollowingUseCase fetchFollowing,
    required FetchFollowingClosedEventUseCase fetchClosed,
    required UnfollowUseCase unfollow,
  })  : _fetchFollowing = fetchFollowing,
        _fetchClosed = fetchClosed,
        _unfollow = unfollow,
        super(const FollowingEventInitial());

  final FetchFollowingUseCase _fetchFollowing;
  final FetchFollowingClosedEventUseCase _fetchClosed;
  final UnfollowUseCase _unfollow;

  Future<void> load() async {
    emit(const FollowingEventLoading());
    final upcoming = await _fetchFollowing();
    final closed = await _fetchClosed();
    if (isClosed) return; // the page may be gone after an await

    final error = upcoming.tryGetError() ?? closed.tryGetError();
    if (error != null) {
      emit(FollowingEventFailure(error));
      return;
    }
    final up = upcoming.tryGetSuccess() ?? const [];
    final cl = closed.tryGetSuccess() ?? const [];
    emit(up.isEmpty && cl.isEmpty
        ? const FollowingEventEmpty()
        : FollowingEventLoaded(upcoming: up, closed: cl));
  }
}
```

Rules:
- Constructor takes **usecases only** (or a small interface such as `AuthSession`). No repository impl, no `Dio`, no `Get.find`, no `BuildContext`.
- `emit` is never called after an `await` without `if (isClosed) return;`.
- A bloc **never** shows a dialog, toast, snackbar or navigates, and never reads `Get.arguments`. It emits a state; the page reacts.
- A one-time effect (show error, navigate after success) is a state the listener consumes (`FollowingEventFailure`, `BookingSucceeded`); do not store it in a flag you must reset.
- A Bloc with events: `on<SearchChanged>(_onSearchChanged, transformer: debounce(const Duration(milliseconds: 400)))`. Write `debounce` once in `core/utils` as `(events, mapper) => events.debounce(d).switchMap(mapper)` using `stream_transform`; `restartable`, `droppable` and `sequential` come from `bloc_concurrency`, which has **no** debounce. The task that first uses one lists `pubspec.yaml` in its `files:` to declare it (`stream_transform` is only a transitive dependency today); otherwise the need goes under `Open questions`.
- Dispose anything you own (`StreamSubscription`, timers) in `close()`.

## 4. The page

```dart
class FollowingEventPage extends StatelessWidget {
  const FollowingEventPage({super.key});

  @override
  Widget build(BuildContext context) {
    return BlocProvider(
      create: (_) => dp<FollowingEventCubit>()..load(),
      child: const _FollowingEventView(),
    );
  }
}

class _FollowingEventView extends StatelessWidget {
  const _FollowingEventView();

  @override
  Widget build(BuildContext context) {
    return BlocListener<FollowingEventCubit, FollowingEventState>(
      listenWhen: (_, s) => s is FollowingEventFailure,
      listener: (context, s) => DialogHelper.of(context)
          .showErrorDialog(title: (s as FollowingEventFailure).failure.message),
      child: BlocBuilder<FollowingEventCubit, FollowingEventState>(
        builder: (context, state) => switch (state) {
          FollowingEventInitial() || FollowingEventLoading() => const _Loading(),
          FollowingEventEmpty() => const _Empty(),
          FollowingEventFailure() => const _Retry(),
          FollowingEventLoaded(:final upcoming, :final closed) =>
            _List(upcoming: upcoming, closed: closed),
        },
      ),
    );
  }
}
```

- `BlocBuilder` = what to draw (pure). `BlocListener` = one-time reactions (dialog, toast, navigation). `BlocConsumer` only when both are needed in the same place.
- The exhaustive `switch` on the sealed state is mandatory: the compiler then forces every state to be drawn.
- Narrow rebuilds with `buildWhen`, `BlocSelector` or `context.select` when a builder holds a list or more than about 15 widgets and only part of the state changes.
- Read in callbacks with `context.read<X>()`; in `build` with `context.watch`/`BlocBuilder`. Never `context.read` inside `build` to display data.
- Show errors with `failure.messageKey.tr` once `Failure` is migrated; until then `failure.message` (`flutter-app-standard` G1). With an API on `Response: coded` there is no "until then": `message` is a name there (`flutter-app-architecture`, "API errors").
- Route arguments (transition): the page reads `Get.arguments`, then `create: (_) => dp<EventDetailCubit>()..load(eventId)`.
- A modal route (dialog, bottom sheet) that needs the parent's bloc gets `BlocProvider.value(value: context.read<X>(), child: ...)`.
- A page inside a tab shell (`MainPage`) is removed from the tree when its tab is not selected (the shell draws `if (index == n)`), so a page-level `BlocProvider` reloads on every tab switch and `AutomaticKeepAliveClientMixin` does not help. Default: create the cubit in the tab page, accept the reload, and record it under `Open questions` of the done file. Keeping state across tabs needs the shell itself migrated to a cubit, which is its own task (a shell that is still a `GetxController` must not host a bloc).

## 5. Dependency injection with get_it

`lib/injection.dart` owns `GetIt dp` and `dpInit()`. Each feature has `features/<f>/<f>_injection.dart` with one `void register<F>()`, called from `dpInit()`.

```dart
// features/following/following_injection.dart
void registerFollowing() {
  dp
    ..registerLazySingleton<FollowingRemoteDataSource>(
        () => FollowingRemoteDataSourceImpl(dp<Dio>(instanceName: 'authorized')))
    ..registerLazySingleton<FollowingRepository>(
        () => FollowingRepositoryImpl(dp(), dp()))
    ..registerFactory(() => FetchFollowingUseCase(dp()))
    ..registerFactory(() => UnfollowUseCase(dp()))
    ..registerFactory(() => FollowingEventCubit(
          fetchFollowing: dp(),
          fetchClosed: dp(),
          unfollow: dp(),
        ));
}
```

| Kind | Registration |
|---|---|
| `Dio` ('public', 'authorized'), `NetworkInfo`, `RequestGuard`, datasources, repositories, services | `registerLazySingleton` |
| usecases | `registerFactory` (cheap, stateless) |
| Cubit/Bloc | **`registerFactory` only**; a singleton bloc keeps state across logout and across screens |

- Core registrations live in `dpInit()` before the features (`Dio` ×2, `NetworkInfo`, `RequestGuard`, `SharedPrefRepository`, `AuthSession`, the wrapper of the legacy `AppService`: members in `flutter-app-architecture` §7).
- A page gets its bloc from `dp<...>()` inside `BlocProvider.create`; widgets below get it from the context, never from `dp`.
- `dp` is called only in `lib/injection.dart`, `*_injection.dart` and in a page's `BlocProvider.create`. Never inside a bloc, usecase, repository, entity or ordinary widget (that is a hidden dependency).
- Tests replace a registration with `dp.registerFactory(...)` after `dp.reset()` (`flutter-app-testing`).

## 6. Logout and lifetime

On logout: clear the session, `Navigator`/route to login, and let the page-level blocs be disposed with their routes. App-level cubits in the root provider expose `reset()`; call it on logout. Do not `dp.reset()` in production.

## 7. Legacy translation table (when you must read old code)

| GetX | bloc |
|---|---|
| `GetxController` + `onInit` | `Cubit` + a `load()` called in `BlocProvider.create` |
| `Rx<T>` / `.obs` | a field of a sealed state |
| `Obx(() => ...)` | `BlocBuilder` / `BlocSelector` |
| `FetchState` enum + `stateErrorMessage` | `Loading` / `Empty` / `Loaded` / `Failure` states |
| `Bindings.dependencies()` | `register<Feature>()` in get_it |
| `Get.find<C>()` | `context.read<C>()` (below the provider) |
| `Get.toNamed`, `Get.arguments`, dialogs in the controller | `BlocListener` in the page (transition) |
