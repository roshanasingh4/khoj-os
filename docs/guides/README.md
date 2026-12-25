# User guides

The Khoj OS user guides, in English (`en/`) and Hindi (`hi/`). One source for two builds:

- the parent dashboard shows them at `/help` (`dashboard/internal/web/handlers_help.go`), with search;
- the OS Help app (`help/`) renders the guides marked for the OS to static pages at `/help/` on every computer, so the
  student guides and the troubleshooting guides work without internet.

`guides.yml` checks them on every push: a Hindi file for every English one, Markdown lint, the renderer's own checks,
links between guides, and Playwright screenshots of the help pages (artifact `guides-screenshots`).

## Writing a guide

Write for someone who rarely uses a computer: short sentences, one action per step, the words the screen shows.
Use अभिभावक in Hindi, never माता-पिता. No em dashes. Describe only what Khoj OS really does today: if a feature is not
built yet, the guide has `status: planned` and says what works instead.

```markdown
---
title: Set hours and a daily limit
summary: One sentence that says what the guide helps with.
section: parents          # parents, teachers, admins, troubleshooting or students
order: 20                 # place in the section
status: ready             # ready, early (development builds only) or planned (not in Khoj OS yet)
where: dashboard          # dashboard, os or both
---

A short first paragraph.

## A section

1. One action per step. Press [[Save rules]].

   ![What the picture shows](shot:dash-rules-hours)

2. The next step.

> [!tip]
> A tip. Also [!note] and [!warning].
```

- `[[Save rules]]` draws a button as it looks on screen. Use the exact label, in Hindi in the Hindi guide.
- `![caption](shot:id)` is a screenshot. Every id is listed in `shots.tsv` with the CI artifact and file it comes from,
  or `-` when no workflow takes that picture yet (the guide then shows a placeholder).
- Links: `[text](other-guide)` for another guide, `[text](https://...)` for a website.
- Allowed: `##` and `###` headings, paragraphs, numbered steps, `-` lists, callouts, `**bold**`, `` `code` ``, fenced
  code blocks. No HTML and no other pictures.
- The Hindi file has the same name, front matter (except title and summary), steps, screenshots and links.

## Screenshots

Screenshots are never committed. `ci/pull-shots.sh <dir>` downloads the latest screenshot artifacts from `main` and
copies them to `<dir>/<id>.<lang>.png`. The dashboard shows them when `KHOJ_HELP_SHOTS=<dir>` is set, and
`help/cmd/khoj-help-build -shots <dir>` puts them in the OS Help app. `guides.yml` does both and uploads the result
as the `guides-site` artifact, and runs again whenever a workflow that takes screenshots finishes on `main`.
