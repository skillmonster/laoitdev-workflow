# Navigation Blocking

Block navigation away from a page when there is unsaved state (e.g. form submitting, dirty form). Uses `useBlocker` from `@tanstack/react-router`.

## Basic — block while mutation is pending

```tsx
import { useBlocker } from '@tanstack/react-router'

useBlocker({ shouldBlockFn: () => mutation.isPending })
```

`shouldBlockFn` is called on every attempted navigation. Return `true` to block, `false` to allow. Can be `async`. Without `withResolver`, router 1.170 shows nothing: the navigation is blocked silently (older versions showed the browser's `confirm`), so always pair the blocker with the dialog below.

## Custom dialog with `withResolver`

Read "has changes" from the form's `isDefaultValue`, not `isDirty`: `isDirty` stays true after the user types the initial value back. Set `withResolver: true` to receive `proceed` / `reset` for a custom confirmation dialog. The `status`/`proceed`/`reset` wiring below is the routing-relevant part; the dialog markup itself is UI-library implementation detail — this project's dialog primitive is MUI's `Dialog` (see `frontend-theme-mui`):

```tsx
import { useBlocker } from '@tanstack/react-router'
import { useSelector } from '@tanstack/react-form'

export function FeatureForm() {
  const mutation = useUpdateFeature()
  const hasChanges = useSelector(form.store, (s) => !s.isDefaultValue)

  const { status, proceed, reset } = useBlocker({
    shouldBlockFn: () => hasChanges || mutation.isPending,
    withResolver: true,
    enableBeforeUnload: () => hasChanges,
  })

  return (
    <>
      {/* form fields */}

      <Dialog open={status === 'blocked'} onClose={reset}>
        <DialogTitle>{t('common.unsavedChanges')}</DialogTitle>
        <DialogActions>
          <Button onClick={reset}>{t('common.stayOnPage')}</Button>
          <Button onClick={proceed} color="error">{t('common.leavePage')}</Button>
        </DialogActions>
      </Dialog>
    </>
  )
}
```

## `Block` component (declarative alternative)

```tsx
import { Block } from '@tanstack/react-router'

<Block shouldBlockFn={() => hasChanges} enableBeforeUnload={() => hasChanges} withResolver>
  {({ status, proceed, reset }) =>
    status === 'blocked' ? (
      <Dialog open onClose={reset}>
        <DialogTitle>{t('common.unsavedChanges')}</DialogTitle>
        <DialogActions>
          <Button onClick={reset}>{t('common.cancel')}</Button>
          <Button onClick={proceed} color="error">{t('common.leave')}</Button>
        </DialogActions>
      </Dialog>
    ) : null
  }
</Block>
```

## Options

| Option | Type | Default | Description |
|---|---|---|---|
| `shouldBlockFn` | `(args) => boolean \| Promise<boolean>` | — | Return `true` to block |
| `withResolver` | `boolean` | `false` | Enables `proceed` / `reset` for custom UI |
| `disabled` | `boolean` | `false` | Dynamically disable without unmounting |
| `enableBeforeUnload` | `boolean \| (() => boolean)` | `true` | Also shows the browser's "Leave site?" on reload and hard navigation. `true` asks every time without calling `shouldBlockFn` (a clean form asks on reload), so pass a function that returns whether there are changes, or `false` |

## `shouldBlockFn` args

```ts
shouldBlockFn: ({ current, next, action }) => {
  // current / next: { routeId, fullPath, pathname, params, search }
  // action: 'PUSH' | 'POP' | 'REPLACE'

  // Block only when navigating to a different page, not just changing search params
  return current.pathname !== next.pathname && isDirty
}
```
