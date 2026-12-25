# User guides

The Khoj OS user guides, in English (`en/`) and Hindi (`hi/`), with Marathi (`mr/`), Gujarati (`gu/`), Bengali
(`bn/`), Tamil (`ta/`), Telugu (`te/`) and Kannada (`kn/`) being translated. One source for two builds:

- the parent dashboard shows them at `/help` (`dashboard/internal/web/handlers_help.go`), with search;
- the OS Help app (`help/`) renders the guides marked for the OS to static pages at `/help/` on every computer, so the
  student guides and the troubleshooting guides work without internet.

`guides.yml` checks them on every push: a Hindi file for every English one, Markdown lint, the renderer's own checks,
links between guides, and Playwright screenshots of the help pages (artifact `guides-screenshots`).

## Writing a guide

Write for someone who rarely uses a computer: short sentences, one action per step, the words the screen shows.
In Hindi use माता-पिता (or "माता-पिता या टीचर" where a teacher also applies), never अभिभावक, except when quoting a
screen that still says it. No em dashes. Describe only what Khoj OS really does today: if a feature is not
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

## Translating into another language

English and Hindi have every guide. The other languages get guides one at a time; until a guide is translated, the
dashboard and the Help app show it in the fallback language with a note ("This guide is not in Tamil yet, so it is
shown in English."). Marathi and Gujarati fall back to Hindi, then English; Bengali, Tamil, Telugu and Kannada to
English, then Hindi (`locales.go`). The dashboard shows them in the language chosen in its header; the Help app on
the computer follows the computer's language once the shell offers it.

1. Copy `en/<slug>.md` (or `hi/<slug>.md`) to `<lang>/<slug>.md`, for example `ta/helplines.md`. Start with
   `helplines.md` and `staying-safe.md`.
2. Translate the title, the summary and the text. Keep the rest of the front matter, the numbered steps, the
   screenshots (`shot:` ids) and the links exactly as in English: the checks compare them.
3. Translate button labels in `[[...]]` to what the screen shows in that language. If the screen is not translated
   yet, keep the English label.
4. Translate the labels in `<lang>/labels.tsv`: remove the `# ` in front of a line and replace the English after the
   tab. Keep `{n}`, `{q}`, `{lang}` and `{shown}`.

`guides.yml` checks every file: an English guide with the same name, the same steps, screenshots and links, and the
Markdown lint.

## Screenshots

Screenshots are never committed. `ci/pull-shots.sh <dir>` downloads the latest screenshot artifacts from `main` and
copies them to `<dir>/<id>.<lang>.png`. The dashboard shows them when `KHOJ_HELP_SHOTS=<dir>` is set, and
`help/cmd/khoj-help-build -shots <dir>` puts them in the OS Help app. `guides.yml` does both and uploads the result
as the `guides-site` artifact, and runs again every night with the newest ones.
