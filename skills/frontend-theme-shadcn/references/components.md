# Components — shadcn/ui Usage

Components live in **your repo** at `src/components/ui/*` (added via `bunx shadcn@latest add <name>`). You own the source — read/edit it when needed. Import from `@/components/ui/*`.

## Adding components

```
bunx shadcn@latest add button input textarea select checkbox switch label
bunx shadcn@latest add card dialog alert-dialog dropdown-menu popover
bunx shadcn@latest add table badge tooltip sonner calendar
```

## Core components

### Button
```tsx
import { Button } from '@/components/ui/button'
<Button>Default</Button>
<Button variant="destructive">Delete</Button>
<Button variant="outline">Cancel</Button>
<Button variant="ghost" size="icon"><Pencil /></Button>
<Button asChild><Link href="/x">Go</Link></Button>   {/* Radix: polymorphic via Slot. Base UI: <Button render={<Link href="/x" />}>Go</Button> */}
```
Variants: `default | destructive | outline | secondary | ghost | link`. Sizes: `default | sm | lg | icon`.

> Unlike MUI, shadcn Buttons render other elements: `asChild` on Radix projects, `render={...}` on Base UI projects (see `references/radix.md` / `references/base-ui.md`). Wrapping a `<Link>` this way is the idiomatic way to make a button navigate.
>
> Snippets in this file use the Radix shape (`asChild`). On Base UI projects translate them with `references/base-ui.md`.

### Card
```tsx
import { Card, CardHeader, CardTitle, CardDescription, CardContent, CardFooter } from '@/components/ui/card'
<Card>
  <CardHeader>
    <CardTitle>Title</CardTitle>
    <CardDescription>Subtitle</CardDescription>
  </CardHeader>
  <CardContent>…</CardContent>
  <CardFooter>…</CardFooter>
</Card>
```

### Dialog
```tsx
import { Dialog, DialogContent, DialogHeader, DialogTitle, DialogTrigger, DialogFooter } from '@/components/ui/dialog'
<Dialog>
  <DialogTrigger asChild><Button>Open</Button></DialogTrigger>
  <DialogContent>
    <DialogHeader><DialogTitle>Edit</DialogTitle></DialogHeader>
    …
    <DialogFooter><Button type="submit">Save</Button></DialogFooter>
  </DialogContent>
</Dialog>
```
For controlled dialogs pass `open` / `onOpenChange`.

### AlertDialog (confirmations)
Use `AlertDialog` for destructive confirmations (replaces MUI's `useDialog`/`ConfirmDialog`):
```tsx
import { AlertDialog, AlertDialogAction, AlertDialogCancel, AlertDialogContent,
  AlertDialogDescription, AlertDialogFooter, AlertDialogHeader, AlertDialogTitle, AlertDialogTrigger } from '@/components/ui/alert-dialog'
<AlertDialog>
  <AlertDialogTrigger asChild><Button variant="destructive">Delete</Button></AlertDialogTrigger>
  <AlertDialogContent>
    <AlertDialogHeader>
      <AlertDialogTitle>Are you sure?</AlertDialogTitle>
      <AlertDialogDescription>This cannot be undone.</AlertDialogDescription>
    </AlertDialogHeader>
    <AlertDialogFooter>
      <AlertDialogCancel>Cancel</AlertDialogCancel>
      <AlertDialogAction onClick={handleDelete}>Delete</AlertDialogAction>
    </AlertDialogFooter>
  </AlertDialogContent>
</AlertDialog>
```
For an imperative `confirm()`-style API (like the MUI project's `useDialog`), wrap `AlertDialog` in a promise-based provider mounted once at the app root.

### Toast — sonner (replaces MUI Snackbar)
```tsx
import { Toaster } from '@/components/ui/sonner'   // mount once in providers
import { toast } from 'sonner'

toast.success(t('feature.updateSuccess'))
toast.error(translateError(error))
```

### Badge / Chip
```tsx
import { Badge } from '@/components/ui/badge'
<Badge variant="secondary">Active</Badge>
<Badge variant="destructive">Failed</Badge>
```
For status chips, extend with a cva `tone` variant — see `references/styling.md`.

## Icons — lucide-react

```tsx
import { Pencil, Trash2, Eye, MoreVertical, Plus } from 'lucide-react'
<Pencil className="h-4 w-4" />
```
Size with `h-*/w-*`, color inherits `currentColor` (set via `text-*`). Browse at https://lucide.dev. This replaces `@mui/icons-material`.

## Typography

No `<Typography>` component — use Tailwind classes on semantic elements:

| MUI variant | Tailwind |
|---|---|
| `h1` | `text-3xl font-bold` |
| `h4` | `text-xl font-semibold` |
| `h6` | `text-base font-semibold` |
| `body1` | `text-[15px]` |
| `body2` | `text-sm` |
| `caption` | `text-xs text-muted-foreground` |

## MUI → shadcn quick map

| MUI | shadcn |
|---|---|
| `<Stack>` / `<Grid>` | `<div>` + Tailwind flex/grid (`references/layout.md`) |
| `<Typography>` | Tailwind text classes on `<h*>`/`<p>` |
| `<Paper>` | `<Card>` |
| `<TextField>` | `<Input>` / `<Textarea>` (+ `<Label>`) |
| `<Select>` | `<Select>` (Radix) |
| `<Autocomplete>` | `<Command>` in a `<Popover>` (combobox pattern) |
| `<Snackbar>` | `sonner` `toast()` |
| `<Dialog>` confirm | `<AlertDialog>` |
| `@mui/icons-material` | `lucide-react` |
| `sx={{…}}` | `className` + `cn()` |
