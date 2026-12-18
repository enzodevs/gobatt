# Build a page people can use

Follow this when you add or change what a person sees: decide here, build with `craft-rules.md`, then come back to the checklist. `pages.md` covers routes and data. Copy the starter:

| Need | Start from |
|---|---|
| List or detail page | `routes/index.tsx`, `routes/workspaces.$workspace.tsx` |
| One task on a bare page | `pages/focused.tsx` |
| Buttons, inputs, form errors | `controls.tsx` |
| Loading, failure, empty | `components.tsx` |
| Colors, type, dark mode | `@theme` in `index.css` |

## 1. Contract, before any JSX

Write in your plan: **who** uses the page, **what** they came to do and how they know it worked; the **operations** it calls in `api/openapi.json`; what is **out** of scope. Read each operation's handler and give every answer words and a next step:

| The API says | The page shows |
|---|---|
| nothing yet | `Loading`, naming what loads |
| empty list | `Notice`: why, and the first step. "Nothing yet", "no match" and "not allowed to see" differ |
| list | one item, a 100-character name; pages past 100 rows |
| 400, 422 | the message under its field; input stays |
| 401 | nothing: `main.tsx` returns to sign-in |
| 403 | what is not allowed and who can do it |
| 404 | "It does not exist or you cannot see it", a way back |
| 409 | what changed meanwhile, with fresh data |
| 429, 5xx, offline | `explain(error)` and a retry |
| success | what happened, what is next; stale queries invalidated |

Never show a raw 5xx message or a blank region.

## 2. Look, before code

In a product, familiar beats original: spend character on words, type and one color. Write three lines:

- **Scene:** who, where, in what light. It decides density and light or dark.
- **Reference:** one real product or object by name, and what you take from it. Not "clean and modern".
- **Accent:** one hue and why. It marks the primary action, selection and links: at most a tenth of the screen.

Then change tokens, not pages: `@theme` and its dark block, `APP_NAME` in `lib/title.ts`, the title in `index.html`, `public/favicon.svg`.

Avoid the generated look: gradient text, a card around every group, an icon tile over every heading, small uppercase labels everywhere, unrequested metric cards.

## 3. Before calling it done

Run `scripts/dev.sh` and, in `web/`, `pnpm dev`, use the page, and fix each "no":

- [ ] Can a stranger say in five seconds what to do?
- [ ] Seen: every state from step 1, including offline and 429?
- [ ] 320px and 200% zoom: no sideways scroll, nothing cut off?
- [ ] Keyboard only: everything reachable, focus visible and never lost?
- [ ] Dark and light: all text readable?
- [ ] Longest name, no rows, 100 rows: all hold?
- [ ] Two fast presses on each writing button: one request?
- [ ] Does it recall your reference, not a template?
- [ ] Nothing left to remove?

Then `gobatt check`. Report what you looked at and what you did not.
