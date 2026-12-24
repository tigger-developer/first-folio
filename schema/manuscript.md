---
schema: https://github.com/tigger-developer/first-folio/blob/master/schema/manuscript.md
title: First Folio Markdown Manuscript Schema
version: "0.6"
updated: 2026-12-24
last-updated: 2026-12-24
---

# Markdown Manuscript Schema

This is First Folio's **limited Markdown prose format**, separate from its
script format. Only the structures described here belong to the manuscript
contract. `folio manuscript` reads this source and renders Typst, PDF, DOCX, ODT or EPUB.

**Reference example:** [The Glass Orchard](../examples/dummy-manuscript.md).

## Frontmatter

Document metadata is a YAML block at the beginning of the file:

```yaml
---
schema: https://github.com/tigger-developer/first-folio/blob/master/schema/manuscript.md
title: The Glass Orchard
subtitle: A Novel
author: Example Author
attribution: by
date: "2026-09-10"
version: Draft 1
wordcount: auto
contact-name: Example Agent
address: 100 Example Street / Sample City
phone: +353 1 000 0000
email: author@example.invalid
website: https://example.invalid
---
```

- `schema` identifies this source format.
- `title`, `subtitle`, and `author` identify the manuscript.
- `attribution` is an optional author prefix; it defaults to empty.
  `author-attribution` is a compatibility alias.
- `date` and `version` provide the manuscript date and draft label.
- `wordcount` accepts literal display text or the reserved value `auto`. Literal
  and numeric values remain display text. `auto` calculates ordinary prose and
  block-quotation words for rendered PDF, DOCX and ODT output without rewriting
  this source metadata. Configure its presentation with
  `folio.manuscript.wordcount-format`; see the
  [configuration reference](../docs/config.md#automatic-manuscript-word-counts).
- `contact-name`, `address`, `phone`, `email`, and `website` supply optional
  contact details. Contact name does not default to the author.

Metadata is interpreted as strings. ISO date strings preserve the date's
meaning; manuscript configuration controls the rendered date format.
The schema document's own YAML `version` describes this definition, while a
manuscript's `version` describes its draft.

The first resolved input may also contain `folio:` and `render:` configuration
mappings. They merge recursively above global configuration and below local
layout files; partial font objects retain properties from both layers. Local
values win on conflicts. Later input files cannot supply configuration mappings.
The namespaces must be mappings and effective values use the normal configuration
validators. See [source configuration](../docs/config.md#manuscript-source-configuration).

## Prose structure

| Source form | Meaning |
|---|---|
| `# PART ONE` | Part division |
| `## Chapter 1` | Chapter |
| `### Section` and deeper headings | Local section |
| Plain paragraphs separated by blank lines | Prose |
| `***`, `---` or `___` on its own line, with blank lines around it | Scene break |

Only hash-prefixed headings are supported. Underlined headings are not.
The scene-break marker defaults to a centred `#` in rendered output.
Part and chapter numbering and layout are controlled by manuscript configuration.

Only a prose paragraph immediately following a chapter heading is flush left.
Other prose uses the configured paragraph indent, including prose after a
blockquote or code block that opens a chapter.

## Inline syntax and blocks

| Source form | Meaning |
|---|---|
| `**bold**` | Bold |
| `*italic*` | Italic |
| `~~deleted~~` | Strikethrough |
| A backtick code span within prose | Inline monospace text |
| A backtick code span alone on a line | Monospace block |
| A fenced code block | Monospace block |
| `--` and `---` within text | En dash and em dash |
| `[^note]` with a `[^note]: Explanation.` definition | Footnote |
| `> Quoted prose.` | Blockquote |
| `[label](URL)` | Link |
| Bulleted and numbered lists | Lists |
| Pipe tables | Tables |

Blockquotes are prose quotations in this format. The linked example shows
supported quotations, links, lists, tables, and emphasis together.

## Sign a foreword

Place the credit immediately after the last paragraph in the same file.

```markdown
::: signature
**Nora Bell**
_Editor of The Harbour Review_
:::
```

Start both delimiters in column one. Use exactly three colons and lower-case `signature`.
Each non-empty line starts a new line. Long credentials wrap naturally.
Use inline formatting and absolute HTTP or HTTPS links. Keep headings,
lists, images, footnotes and nested blocks outside the signature.
Use a fenced code block to print the delimiters literally.

**Signatures contribute no automatic words** and leave book authorship and
contents unchanged. PDF and exported Typst keep the closing paragraph with
the credit when both fit on a fresh page. A longer paragraph can flow, and
a credit taller than a page can split. DOCX and ODT use an editable paragraph.
Office and EPUB readers decide where to break pages.
See [signature settings](../docs/config.md#manuscript-signatures).

## Limits and private material

HTML blocks, source-document images, and Fountain input are outside the
manuscript contract. Support for the listed constructs does not imply support
for a general Markdown standard or every extension available in the parser.

A trailing `<!-- notoc -->` on an ATX heading omits its branch from generated contents, including EPUB navigation. Body headings, numbering, links and PDF bookmarks retain their ordinary behaviour. A peer or shallower heading ends the exclusion. `noexport` takes precedence when both directives occur.
A trailing `<!-- unnumbered -->` comment on a part or chapter prints only its title and skips its counter. Contents membership and child numbering follow their usual rules.

On H1 only, `<!-- layout: chapter -->` selects chapter positioning, alignment, spacing, page breaks, blank pages, header and footer suppression and opening paragraph style. The heading keeps its part number policy, running fields and contents level. The next part uses its usual layout. Combine the two directives for an unnumbered opening or closing section, for example `# Afterword <!-- unnumbered --> <!-- layout: chapter -->`.

The existing parser excludes private sections marked by a heading followed by
an HTML comment containing the word `noexport`, ending at the next heading of
the same or a higher level. It also excludes standalone HTML-comment notes.
This legacy convention is described here without embedding HTML comments in
the schema document or its examples.

## Output boundary

The existing Markdown serializer adds this schema URL even when metadata is
empty. The public manuscript command selects Typst, PDF, DOCX, ODT or EPUB by target extension.
The schema declaration does not itself introduce Markdown or Org output modes.
Typst and PDF output do not receive a schema declaration.

## Related documentation

- [Markdown manuscript format reference](../docs/format-manuscript-markdown.md).
- [Org manuscript schema](manuscript.org).
- [Manuscript configuration](../docs/config.md).

## Revision history

- 0.6 (2026-12-24) Define signature divs.

- 0.3, 2026-09-10: Rewrite around the limited prose contract; use YAML version
  metadata and remove literal HTML comments from the schema document.
- 0.2, 2026-09-10: Record serializer and output boundaries.
- 0.1, 2026-09-10: Initial definition, superseded by this rewrite.

## Document history

- 0.4 (2026-09-25): Added configuration frontmatter and its merge boundary.

## Publisher logo

The optional `folio.publisher-logo` mapping accepts `enabled`, `path`, `size` and `bottom-offset`. See [publisher logo settings](../docs/folio-manuscript-help.md#publisher-logo).

## EPUB publication

For EPUB, provide a title. A missing identifier and ebook ISBN trigger a warning and a generated UUID. Set an optional BCP 47 language tag and rights statement. The complete invocation and shared cover fields are in [EPUB publication](../docs/folio-manuscript-help.md#epub-publication).
