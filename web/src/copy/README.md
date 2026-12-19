# Editing help and onboarding text

All wording for `/help`, hints and the admin checklist/posters lives in this folder. Components only read it.

| File | What's in it |
|---|---|
| `help.ts` | Every `/help` section, the glossary, the FAQ |
| `hints.ts` | "What's this?" labels, explanations when a button is missing, the `/upcoming` "How it works" steps |
| `admin.ts` | Admin go-live checklist, printed QR poster wording |

## Keep it short

On `/help`, each section shows only its **title** and one-line **summary** until someone taps it. Write the summary
so it answers the question by itself, and keep the body to the details. A section with an empty body (and no
diagram) is left off the page. Chapters (and their order) are the `chapters`
list at the top of `help.ts`.

The small diagrams take their labels from `diagrams` and `statusGuide` in `help.ts`. Keep diagram labels to a few
words; they sit in narrow boxes on a phone.

## Markup (in any string)

- A blank line starts a new paragraph.
- Lines starting with `- ` make a bullet list.
- `**bold**`
- `[link text](/help#kiln-days)` links inside the app (paths starting with `/` only).
- `{min_notice_hours}` is replaced with the studio's current setting. Available: `timezone`, `min_notice_hours`,
  `request_cutoff_hours`, `underfilled_threshold_pct`, `missed_start_grace_minutes`, `missed_unload_grace_minutes`,
  `escalation_grace_minutes`, `day_reminder_hour`, `public_page_days_ahead`, `auto_complete_hours`, plus `community`
  and `platform` (Discord or Slack) for the reader.

Use backtick strings for multi-line text, and write a literal backtick or `${` as `\`` or `\${`.

## Don't rename

Keys (like `kilnDays`) are what the code looks up, so change the **text**, not the key. `pnpm test` (run in `web/`)
catches a deleted key, a link to a help section that doesn't exist, or a placeholder name that isn't available;
`pnpm exec tsc` catches a renamed one. Section ids for links are in `src/help/anchors.ts`.
