---
title: Org-mode Manuscript Format
version: "0.13"
last-updated: 2027-01-01
---

# Org-mode Manuscript Format

Org-mode manuscript input uses org front matter and headings for prose manuscript structure. It is separate from the org-mode stage-play contract.

The [Org manuscript schema](../schema/manuscript.org) defines its declaration and source structure. Examples include the full schema URL. The public manuscript command writes Typst, PDF, DOCX, ODT or EPUB. There is currently no manuscript Org writer.

## Metadata Contract

All org front matter values are treated as manuscript strings. `#+WORDCOUNT: about 90,000 words`, `#+WORDCOUNT: approx 100k words`, `#+WORDCOUNT: 20.000 mots`, and `#+WORDCOUNT: 90000` render as entered. `#+WORDCOUNT: auto` instead calculates ordinary prose and block-quotation words for PDF, DOCX and ODT without modifying the source. Its token rule, exclusions and example-driven display format are documented under [automatic manuscript word counts](config.md#automatic-manuscript-word-counts). Dates should be written as ISO strings such as `2026-07-06`; rendered output uses `folio.manuscript.date-format`.

The Org parser currently ignores the two attribution keywords described below. Use `--attribution` to set the book author prefix. A signature has no effect on that prefix.

Supported front matter fields are `TITLE`, `SUBTITLE`, `AUTHOR`, `ATTRIBUTION`, `DATE`, `VERSION`, `WORDCOUNT`, `CONTACT-NAME`, `ADDRESS`, `PHONE`, `EMAIL`, and `WEBSITE`. `ATTRIBUTION` is optional and defaults to empty; when set, it prefixes the author name with a space, so `#+ATTRIBUTION: by` and `#+AUTHOR: Example Author` render as `by Example Author`. `AUTHOR-ATTRIBUTION` is accepted as a compatibility alias. `CONTACT-NAME` is optional and is used only for the title-page contact block; it does not default to the manuscript author.

## Element Schema

| Org syntax | Manuscript meaning |
|---|---|
| `#+TITLE: The Glass Orchard` | Manuscript title |
| `#+SUBTITLE: A Novel` | Subtitle |
| `#+AUTHOR: Example Author` | Author name |
| `#+ATTRIBUTION: by` | Optional author attribution prefix |
| `#+DATE: 2026-07-06` | Manuscript date |
| `#+VERSION: Draft 4` | Draft/version marker |
| `#+WORDCOUNT: auto` | Calculated prose word count; literal text remains supported |
| `#+CONTACT-NAME: Example Agent` | Optional title-page contact name |
| `#+ADDRESS: ...` | Postal address |
| `#+PHONE: ...` | Phone number |
| `#+EMAIL: ...` | Email address |
| `#+WEBSITE: ...` | Website |
| `* PART ONE` | Part divider page |
| `** Chapter 1` | Chapter start page |
| `*** Section` and deeper | Local section heading |
| Plain paragraphs | Body prose |
| Five or more hyphens or underscores (`-----` or `_____`) on its own line | Section break, rendered as the configured manuscript scene-break marker |
| `*bold*` | Bold text |
| `/italic/` | Italic text |
| `_marked_` | Pale yellow (`#FFF59D`) highlighting in PDF; underline in DOCX and ODT |
| `+deleted+` | Strikethrough text |
| `=code=`, `~code~` and source blocks | Monospace literal text |
| `--`, `---`, `...` and `\-` | En dash, em dash, ellipsis and discretionary soft hyphen |
| `[fn:name]` and `[fn:name] Text` | Footnote reference and definition |
| Quotes, links, lists, and tables | Standard org-mode document elements |
| `** Keep reading :notoc:` | Keep the heading and its descendants in the book and omit them from generated contents and EPUB navigation. PDF bookmarks and editor headings remain available. |
| `* Foreword :unnumbered:` | On a part or chapter, retain the title in the body and contents and skip its counter. Children keep their own numbering. |
| `* Afterword :unnumbered:chapterlayout:` | Keep a top-level contents entry and start the prose under the heading. Use `:chapterlayout:` alone for a numbered part with chapter layout. |
| Heading tagged `:noexport:` | Private section excluded with children |
| Level-one heading with terminal `:letter:` tag | Embedded correspondence excluded with children |

Fountain is not accepted by manuscript mode. Source-document images are not supported.

Letter exclusion is file-local. For a multi-file manuscript, First Folio
filters each Org input before joining it to the next, so a letter subtree at
physical end of file cannot suppress the following chapter. The boundary
applies to Typst, PDF, DOCX and ODT; `folio letter` remains the command that
consumes the excluded correspondence.

Named footnote definitions may contain paragraphs separated by one blank line.
The next definition, an Org headline, two consecutive blank lines or end of
file ends the note. PDF, DOCX and ODT keep those paragraphs within one note;
literal and code spans protect their contents from the prose substitutions
listed above.

Section breaks default to a centred `#` marker in rendered manuscripts. Override `folio.manuscript.scene-break.marker` in YAML config to use another marker.

Lists and tables default to `0.5em` vertical clearance; quoted and source-code blocks default to `6mm` in the British base, inherited by US. Override `folio.manuscript.list.space-before`, `folio.manuscript.list.space-after`, `folio.manuscript.table.space-before`, `folio.manuscript.table.space-after`, `folio.manuscript.code-block.space-before`, and `folio.manuscript.code-block.space-after` to adjust the respective sides.

Body and quoted text support geometric font stretch and `folio.manuscript.hyphenation: auto|true|false`. Code remains unhyphenated. See [hyphenation modes and stretched-text limits](config.md#manuscript-hyphenation).

Quoted blocks add `quoted-block-spacing` to normal body paragraph separation. Their `quote-block-indent` is the complete left inset, without additional native quote or prose first-line indentation. Both settings use the body font size for `em` units; quote typography remains controlled by `quoted-block.font`.

Code-block clearance adds to normal body paragraph separation, including between consecutive blocks. Vertical `em` clearances use the body font size. Complete-line code spans use this same block layout; code embedded within prose remains inline.

Source blocks take their typography from top-level `folio.mono.font`, the same shared role as verbatim spans; `folio.manuscript.code-block` carries layout only. The former `folio.manuscript.mono.font` path remains a deprecated compatibility input. A configured `stretch` scales the block horizontally by that percentage, matching inline verbatim text, while the block keeps its glyph height, its column alignment and its page breaks.

## Sign a foreword

Place the credit immediately after the last paragraph in the same file.

```org
#+BEGIN_SIGNATURE
*Nora Bell*
/Editor of The Harbour Review/
#+END_SIGNATURE
```

Start both delimiters in column one. Org keywords ignore case.
Each non-empty line starts a new line. Long credentials wrap naturally.
Use inline formatting and absolute HTTP or HTTPS links. Keep headings,
lists, images, footnotes and nested blocks outside the signature.
Use an Org source block to print the delimiters literally.

**Signatures contribute no automatic words** and leave book authorship unchanged.
With [contents bylines](config.md#contents-bylines) enabled, the first non-empty
line credits the immediately preceding part or chapter. A deeper heading ends
that association. Unsigned entries keep their usual text. PDF and exported Typst keep the closing paragraph with
the credit when both fit on a fresh page. A longer paragraph can flow, and
a credit taller than a page can split. DOCX and ODT use an editable paragraph.
Office and EPUB readers decide where to break pages.
See [signature settings](config.md#manuscript-signatures).

## Example

```org
#+SCHEMA: https://github.com/tigger-developer/first-folio/blob/master/schema/manuscript.org
#+TITLE: The Glass Orchard
#+SUBTITLE: A Novel
#+AUTHOR: Example Author
#+ATTRIBUTION: by
#+DATE: 2026-07-06
#+VERSION: Draft 4
#+WORDCOUNT: about 90,000 words
#+CONTACT-NAME: Example Agent
#+ADDRESS: 100 Example Street / Sample City / Exampleland
#+PHONE: +353 1 000 0000
#+EMAIL: author@example.invalid
#+WEBSITE: https://example.invalid

* PART ONE
** Chapter 1
The rain had been falling since Tuesday. The ledger flashed *WAIT* -- then the latch answered --- and Mira typed =nine-bell=.

-----

By noon, the hands had moved backwards twice.

*** Notes :noexport:
This planning note is excluded.
```

## Revision History

- 0.13 (2027-01-01) Document optional contents bylines from signatures.
- 0.12 (2026-12-24) Show Org signatures and their layout.

- 0.10, 2026-12-02: Exclude level-one embedded letter subtrees independently in every Org manuscript input.
- 0.9, 2026-11-09: Render Org underline as pale yellow highlighting in PDF manuscripts while retaining office underline behaviour.
- 0.8, 2026-11-01: Define protected literal spans, ellipsis and soft-hyphen substitutions, and structured multi-paragraph footnotes.
- 0.7, 2026-09-27: Linked stretch and hyphenation controls and reconciled current block-clearance defaults.
- 0.6, 2026-09-26: Document exact quote indentation and additive quote clearance.
- 0.5, 2026-09-25: Clarified additive code-block clearance and complete-line code spans.
- 0.4, 2026-09-17: Record that source blocks take their typography from the monospace font role, that configured stretch scales them proportionally, and that `code-block` carries layout only.
- 0.3, 2026-09-10: Add the Org manuscript schema declaration and use YAML document-version metadata.
- 0.2, 2026-08-10: Previous manuscript-reference revision.

## Publisher logo

An Org manuscript can use `folio.publisher-logo` in its accompanying YAML configuration. Resolve the artwork path relative to the first manuscript file.

## EPUB publication

Use `#+LANGUAGE: en-IE`, `#+IDENTIFIER: urn:example:my-book` and optional `#+RIGHTS:` in the Org manuscript. EPUB embeds source-relative local artwork, including a labelled image such as `[[file:art/apple.png][An apple]]`.
