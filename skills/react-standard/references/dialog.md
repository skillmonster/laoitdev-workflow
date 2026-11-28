# Dialog System

## Overview

The shared dialog system lives in `src/shared/components/dialog/`. It provides an imperative API for confirmation and action dialogs — call `showDialog(config)` from anywhere and it renders the underlying dialog primitive automatically. (This project's dialog primitive is MUI's `Dialog` — see `frontend-theme-mui` if you need its internals.)

Never create new confirmation modals from scratch. Always use this system.

## Setup

`DialogProvider` must wrap the app (or any subtree that needs dialogs). It renders the `<Dialog>` internally:

```tsx
// Typically in your root layout or App.tsx
import { DialogProvider } from '@/shared/components'

export function App() {
  return (
    <DialogProvider>
      <YourRoutes />
    </DialogProvider>
  )
}
```

## Usage

```tsx
import { useDialog } from '@/shared/components'

export function DeleteButton({ id }: { id: number }) {
  const { t } = useTranslation()
  const { showDialog } = useDialog()
  const mutation = useDeleteMutation()

  const handleDelete = () => {
    showDialog({
      title: t('feature.deleteTitle'),
      message: t('feature.deleteMessage'),
      confirmText: t('common.delete'),
      cancelText: t('common.cancel'),
      onConfirm: async () => {
        await mutation.mutateAsync(id)
      },
    })
  }

  return (
    <Button color="error" onClick={handleDelete}>
      {t('common.delete')}
    </Button>
  )
}
```

`onConfirm` can be async — `DialogProvider` awaits it before closing the dialog.

## DialogConfig interface

```ts
interface DialogConfig {
  title: string
  message: string
  confirmText?: string    // default: 'Confirm'
  cancelText?: string     // default: 'Cancel'
  onConfirm?: () => void | Promise<void>
  onCancel?: () => void
}
```

## Closing programmatically

```tsx
const { showDialog, closeDialog } = useDialog()

// closeDialog() dismisses the current dialog without running onConfirm
```

## Common mistake

`useDialog()` throws if used outside `DialogProvider`. If you get `"useDialog must be used within DialogProvider"`, the provider is missing from the component tree above.
