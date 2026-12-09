---
title: Org-mode Play Format
version: "0.15"
last-updated: "2026-12-02"
---

# Org-mode Play Format

Org-mode is the primary authoring format for First Folio. It uses Emacs org-mode heading levels to encode the hierarchical structure of a stage play. This format supports all event-stream elements without loss.

**External reference:** [orgmode.org - Document Structure](https://orgmode.org/manual/Document-Structure.html)

**Intro sections:** H1 headings before the first character dialogue (e.g. Synopsis, Setting, Scene List) are automatically detected as intro material. These render the same as act headers but can be toggled with `render.frontmatter` in [config](config.md).

## Element Schema

### Front Matter

Org-mode keyword lines at the top of the file. Any `#+KEY: value` line is captured by the parser. Org emission adds the destination `SCHEMA` and preserves `TITLE`, `SUBTITLE`, `AUTHOR`, `DATE`, and `VERSION`; arbitrary keys are not guaranteed to survive a text-format round trip. See the [Org script schema](../schema/script.org).

```org
#+SCHEMA: https://github.com/tigger-developer/first-folio/blob/master/schema/script.org
#+TITLE: The Importance of Being Earnest
#+AUTHOR: Oscar Wilde
#+SUBTITLE: A Trivial Comedy for Serious People
#+TEMPLATE: play
```

Standard emitted keys are `SCHEMA`, `TITLE`, `SUBTITLE`, `AUTHOR`, `DATE`, and `VERSION`. The schema declaration is added even if the source has none.

### Acts (H1)

Level-1 headings represent acts. The heading text becomes the act title.

```org
* Act I
* Act II
* Epilogue
```

The special heading `* CHARACTERS` (case-insensitive, singular or plural) is not an act - it introduces a character table (see below).

### Scenes (H2)

Level-2 headings represent scenes within an act.

```org
** Scene 1
** Scene 2 — The Garden
```

Plain paragraphs directly beneath a scene heading are scene introductory
material. PDF, DOCX and ODT omit them when `render.frontmatter` is false;
Markdown and Fountain conversion retain them. A nested heading ends the direct
scene-introduction context.

### Stage Directions (H3)

Level-3 headings represent stage directions (also called action text or narrative). These describe setting, movement, and physical action.

```org
*** A morning room in Algernon's flat in Half-Moon Street.
*** JACK enters through the French windows.
```

Org-mode inline markup is retained in event text and interpreted by source-aware renderers. `*bold*` becomes bold, `/italic/` becomes italic and `+deleted+` becomes strikethrough, including in footnotes. In PDF output from scripts and letters, `_marked_` becomes pale yellow (`#FFF59D`) highlighting. DOCX and ODT retain `_marked_` as underline, and Markdown or Fountain underline remains underline in every format. An opening emphasis marker cannot follow a letter, digit or slash, and its content cannot begin with whitespace. Separator slashes and word-internal forms such as `white/why` therefore remain literal text. In prose, `--` becomes an en dash, `---` an em dash, `...` an ellipsis and `\-` a discretionary soft hyphen. The contents of `=verbatim=` and `~code~` spans remain literal, including those character sequences. Smart-quote policy is unchanged. Text-format emitters do not translate every inline marker between Org, Markdown, and Fountain, so inline emphasis is not guaranteed to retain identical semantics across a text-format round trip.

### Characters (H4)

Level-4 headings introduce a character who is about to speak. The heading contains the character name in ALL CAPS, optionally followed by a parenthetical direction.

```org
**** ALGERNON
**** JACK earnestly
**** LADY BRACKNELL (rising)
**** GWENDOLEN, with great feeling
```

All of the following direction formats are normalized to the same internal representation:

| Syntax | Name | Direction |
|--------|------|-----------|
| `**** BOB softly` | BOB | softly |
| `**** BOB (softly)` | BOB | softly |
| `**** BOB, softly` | BOB | softly |
| `**** BOB, (softly)` | BOB | softly |
| `**** BOB` | BOB | (none) |

Character names support Unicode and numeral components: `CÁIT`, `MAIRÉAD`, `SÉAN`, `PARENT 3`. A following delivery instruction remains separate, for example `**** PARENT 3 (to Fiona)` has the name `PARENT 3` and direction `to Fiona`.
An opening parenthesis starts a direction even when its first word is uppercase: `**** MARY (IGNORING the question)` has the name `MARY` and direction `IGNORING the question`.

### Dialogue

Plain text following an H4 heading. Multiple lines are preserved. Blank lines are consumed silently.

```org
**** ALGERNON
I don't think there is much likelihood, Jack,
of you and Miss Fairfax being united.
```

The same inline-markup limitation applies to dialogue: PDF rendering understands the Org source markers, while text-format emission preserves the event text rather than normalizing all target markers.

### Character Table

A level-1 heading `* CHARACTERS` (or `* CHARACTER`) followed by an org table listing the cast.

```org
* CHARACTERS
|----------+------------------------------|
| ALGERNON | A young man about town       |
| JACK     | His friend, also young       |
| LANE     | Algernon's manservant        |
|----------+------------------------------|
```

Separator rows (`|---+---|`) are ignored. Each data row emits a `character_table_row` event with the name and description.

The name cell accepts comma-separated aliases in a trailing parenthesis, for
example `ALISON (NURSE ALISON)` or `MARGARET (MAGS, MARG.)`. Primary names and
aliases are equal matches for automatic capitalization in stage directions;
dialogue is untouched. Hidden tables still supply the lookup. PDF/Typst cast
lists show only primary names; Org and Markdown conversions retain declarations.
See the [cast-table schema](../schema/script.org) for matching rules.

Document revision 0.6 adds cast-name aliases and automatic capitalization.

### Prop Text

On-stage text (signs, letters, placards) uses a level-3 heading tagged `:prop:`. The parser also accepts the historical list-item form.

```org
*** WELCOME TO THE GARDEN PARTY                              :prop:

- *"WELCOME TO THE GARDEN PARTY"*
```

Both forms emit the same `prop_text` event. First Folio emits the tagged-heading form when writing Org.

### Transitions

A transition uses a level-3 heading tagged `:transition:`. The parser also accepts a level-5 heading as a compatibility form.

```org
*** BLACKOUT                                                :transition:
```

### Footnotes

Org-mode footnote definitions. The reference `[fn:name]` appears inline in dialogue or directions; the definition appears on its own line.

```org
[fn:verse] From Tennyson's "In Memoriam", Canto 27.
```

A definition may contain multiple paragraphs separated by one blank line:

```org
[fn:note] First paragraph.

Second paragraph.

Third paragraph.
```

The next footnote definition, an Org headline, two consecutive blank lines or
end of file ends the definition. PDF, DOCX and ODT retain the paragraphs as one
structured note. Org emission retains the same structure on a parse/emit round
trip.

### Noexport Sections

Any heading tagged `:noexport:` is excluded from output, along with all its children.

```org
*** Notes on staging :noexport:
These are private notes and will not appear in any output.
```

### Embedded Letter Sections

A combined script may contain recipient letters beneath a level-one heading
whose terminal Org tag group contains the exact `letter` tag:

```org
* Cover letters :draft:letter:
** Submission of Example :subject:
Private correspondence.
```

`folio convert` excludes that heading and its complete subtree from Org,
Markdown, Fountain, Typst, PDF, DOCX and ODT output. Eligible play content
resumes at the next level-one heading. A lower-level `:letter:` tag, a tag named
`:letters:` or `:letter:` appearing within visible title text does not start
exclusion. `folio letter` continues to read the original subtree.

## Complete Example

```org
#+SCHEMA: https://github.com/tigger-developer/first-folio/blob/master/schema/script.org
#+TITLE: A Short Play
#+AUTHOR: A. Playwright

* CHARACTERS
|------+------------------|
| BOB  | An ordinary man  |
| CÁIT | His neighbour    |
|------+------------------|

* Act I
** Scene 1
*** A kitchen. Morning. Sunlight through the window.
**** BOB
Good morning.

*** BOB crosses to the kettle.

**** CÁIT (entering)
Is the kettle on?

**** BOB cheerfully
Just boiled.

*** Research notes :noexport:
- Look up kettle brands for period accuracy.
```

## Revision History

- 0.15 (2026-12-02): Exclude schema-conforming embedded letter subtrees from every script conversion output.
- 0.14 (2026-11-09): Render Org underline as pale yellow highlighting in PDF scripts and letters while retaining office and non-Org underline behaviour.
- 0.13 (2026-11-03): Preserve separator and word-internal slashes outside valid Org emphasis boundaries.
- 0.12 (2026-11-01): Define Org special strings, protected literal spans and structured multi-paragraph footnotes.
- 0.11 (2026-10-25): Render Org plus-delimited strikethrough in PDF, DOCX and ODT scripts.
- 0.10 (2026-10-24): Define scene introductory paragraphs and their rendered visibility boundary.
- 0.7 (2026-10-12): Extend source-aware Org emphasis to DOCX and ODT.

- 0.5, 2026-09-10: Document automatic destination-schema emission and use YAML document-version metadata.
- 0.4, 2026-08-10: Previous format-reference revision.
