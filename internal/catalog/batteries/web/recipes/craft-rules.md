# Rules for building a page

Use with `craft.md`. Paths are under `web/src/`.

## Tokens (`index.css`)

- **Color:** `canvas` page, `surface` raised, `ink` text, `muted` secondary, `line` dividers, `control` input borders, `accent`, `danger`. Before using a raw color twice, name its role as a token with a dark value. Contrast: text 4.5:1; input borders and focus rings 3:1. Dark is its own palette: raised surfaces lighter, accent less saturated.
- **Type:** `text-xs` labels, `text-sm` secondary, `text-base` body, `text-2xl` heading (`text-xl` on a focused page). One family, normal to semibold. Paragraphs at most `max-w-prose`. Compared numbers: `tabular-nums`, right-aligned.
- **Space:** steps 1, 2, 3, 4, 6, 8, 12, 16; at least twice as much between groups as inside them.
- **Depth:** `canvas`, then `surface`, then a border. Shadow only on a focused panel or what floats. Inner radius = outer radius − padding.

Blur your eyes: heading, primary action and groups must still stand out, in that order.

## Layout

- Narrow first; add `sm:` and `lg:` where content needs it, never `max-*` breakpoints.
- A flex child holding a name or email: `min-w-0` with `truncate` or `break-words`.
- Targets at least 44px (`min-h-11`). Nothing works only on hover.
- Past four destinations: a real mobile menu (`aria-expanded`, or a bottom bar), not hidden links.
- A wide table scrolls in its own box or becomes a list; the page never scrolls sideways.

## Forms and access

- `Field` and `Button`: a visible label, the right `type`, `autoComplete` and `inputMode`. A placeholder is not a label.
- Check on blur and submit; error under the field; focus the first wrong one. The server decides.
- Never disable submit. `pending` blocks a second press and the label says "Saving…"; return early in `onSubmit` too, since Enter skips the button.
- Reversible: do it, offer undo. Irreversible: a `<dialog>` naming the action and the thing ("Delete 3 invoices"). Optimistic updates only where silent failure is cheap, never for money or deletion.
- `button` acts, `Link` navigates, one `h1`, `ul` for lists. An icon alone needs `aria-label`. Color never carries meaning alone.
- `usePageTitle` on every page. A result without navigation needs `role="status"`; a failure, `role="alert"`.
- Buttons say what happens ("Send invite"). Errors say what happened, then what to do. One name per thing.

## Motion

Move only to show what changed or where it came from: 100–200 ms, ease-out, `transform` and `opacity`, with a `motion-reduce:` version. No `transition-all`, no page-load entrances, no data held back for an effect.

## Performance

- JavaScript at most 150 kB gzip (starter: about 112; `pnpm --dir web build` prints it). Over it, find the costly dependency, then try `tanstackRouter({ target: "react", autoCodeSplitting: true })` in `vite.config.ts`.
- Prefer `<dialog>`, `popover`, `<details>`, `<input type="date">` and CSS to a dependency. Never two component libraries.
- Images: width, height, a modern format. System font, or one self-hosted variable font.
