---
title: DOCX Script Export
version: "1.18"
last-updated: 2026-12-26
---

# DOCX script export

Export Org, Markdown or Fountain scripts to editable DOCX:

```sh
folio convert play.org play.docx
```

The destination extension selects DOCX. For redirected output, use
`folio convert play.org --to docx > play.docx`. Binary terminal output requires
`--force`. DOCX is write-only. Manuscript and letter commands also export DOCX
through mode adapters to the same native writer, as described below.
The writer uses Go's XML and ZIP libraries and needs neither Pandoc nor Typst.

Available fonts are [embedded as complete faces](font-embedding.md), including
bundled Iosevka Publish and XCharter. Unsupported, missing or restricted fonts produce warnings.

## Formatting and editing

| Area | Support and limits |
|------|--------------------|
| British scripts | One continuous table per scene: two-cell dialogue rows and full-width merged direction, prop and transition rows. Headings remain outside the table. |
| US and screenplay | Separate cue and dialogue paragraphs using resolved style geometry. |
| Typography | Role fonts, sizes, regular/bold weights, italic, tracking and integer stretch. Oblique uses italic; unsupported weights fail. |
| British spacing | Single line spacing; speech, direction, prop and transition vertical gaps are half the resolved spacing. Cast entries have no trailing paragraph gap. |
| Introduction paragraphs | Global and direct scene introductory paragraphs use all six font properties at `folio.positioning.frontmatter.paragraph.font`; omitted properties inherit `folio.font`. `render.frontmatter: false` hides both. Headings and speech keep their own roles. |
| Content | Ordered text, inline formatting, cast tables and native footnotes; configured visibility switches apply. |
| Pages | Configured paper, margins and act breaks. Pagination depends on the reading application. Long rows can split across pages. |
| Title | Dedicated or compact title. Without a cover image, vertical positioning remains approximate and date/version remain in-flow. Dedicated cover-image titles use page-relative native drawings and positioned editable text. |
| Running matter | First/odd/even parts and native page fields. A single section uses body running matter for intro pages, with a warning for frontmatter overrides. |

Inline emphasis follows the source format: Org `*bold*` is bold and `/italic/`
is italic; Markdown and Fountain retain `**bold**` and `*italic*`. Org
`+deleted+` and Markdown `~~deleted~~` use native strikethrough. These rules also
apply inside footnotes. Markdown single tildes remain literal. Existing
`**bold**`, `***bold italic***`, underline and literal-code handling remain supported.
Org separator slashes and word-internal forms such as `white/why` remain literal
unless they form a valid boundary-delimited emphasis span.
Org prose also converts `--`, `---`, `...` and `\-` to an en dash, em dash,
ellipsis and discretionary soft hyphen. `=verbatim=` and `~code~` contents are
not transformed. Blank-separated Org footnote paragraphs remain separate
paragraphs within one native note.

### Script cover images

A dedicated script title page accepts the same `folio.cover-image` configuration
as PDF, including background and proportional inset images, overlay and
inset-only dodge placement, localized blur and wash, dodge clearance,
bottom-centre author placement, literal title-position percentages, and image
or solid full-page inset backdrops. Paths and configuration follow the ordinary
PDF YAML cascade, including Markdown YAML and dotted Org frontmatter.

DOCX embeds the prepared PNG and JPEG assets under `word/media`; it never links
to the source file. Native page-relative DrawingML anchors preserve the shared
physical geometry and centred crop. Title, subtitle, author, date and version
remain editable text above the image and treatment layers. The package reuses
the already prepared blurred JPEG backdrop and never reruns Superscale or blur
processing in the office writer. Invalid assets or geometry fail before an
existing target is replaced. LibreOffice and Word-compatible editors may vary
slightly in font metrics; supported title, gap and image boundaries use a 2mm
tolerance.

## Attributed footnotes as comments

By default, all three DOCX commands convert a footnote only when its first
paragraph starts with one of these exact forms:

```text
[Name] wrote: Comment text
[Name] wrote (YYYY-MM-DD HH:MM:SSZ): Comment text
```

The name becomes the Word comment author and the timestamp, when supplied, is
used as an exact UTC comment date. Later footnote paragraphs become later
paragraphs in the same comment. The comment range starts at the paragraph's
first content and ends where the footnote reference occurred, so the complete
source sentence or line is highlighted rather than one character. Ordinary
notes remain native footnotes. Use
`--preserve-footnotes` with `folio convert`, `folio manuscript` or
`folio letter` to disable comment conversion and retain every note. The option
is accepted for PDF and ODT but changes only DOCX output.

The writer rejects source/destination identity, destination symlinks and invalid
XML text. Source size is limited to 32 MiB; generated XML and package sizes are
bounded at 128 MiB. Embedded fonts have a separate 64 MiB budget; the final
expanded package is limited to 256 MiB and 256 entries. Validated file output is staged beside its destination and
published by rename. Existing destination permissions are replaced by mode 0600.

## Manuscripts and letters

Use `folio manuscript chapter.md manuscript.docx` or
`folio letter letters.org --format docx`. Both extend the existing native
DOCX writer with manuscript or letter configuration. Both use shared native
source parsing and require neither Pandoc nor Typst, including manuscript
dry-run and metadata extraction. Both follow their PDF renderer's YAML cascade,
including the first Markdown manuscript input's configuration frontmatter.
Manuscript source syntax and letter recipient
selection remain unchanged.

Ordinary prose uses the editor's natural character baseline. Native paragraph
line boxes control leading and spacing, keeping the caret and selection aligned
with body text. Footnote anchors retain genuine superscripts. Repeated headings
and contents entries share formatting styles by semantic level and effective
properties; bookmarks and page-boundary data remain specific to each instance.

Manuscripts retain editable headings, paragraphs, lists, tables, links and
footnotes, with generated title, contents and copyright matter. Contents use
live page references: update fields in the editor before printing. Native
sections separate numbering and running matter. Letters use recipient-specific
paragraphs and never inherit manuscript running matter. Reader pagination may
differ from PDF; editing and save/reopen need validation in the intended editor.

### Opening-page header/footer fidelity limitation

A manuscript section with special first-page handling uses the odd-page version
of any retained opening header or footer, even when that opening falls on an
even physical page. This is an accepted DOCX fidelity limitation. Special
handling includes opening-header/footer suppression, title sections and contents
continuation padding. Subsequent pages select their odd/even variants normally.

For an ordinary chapter or part opening:

| Opening-page settings | Physical page 43 | Physical page 44 |
|-----------------------|------------------|------------------|
| Keep both bands | Odd header and footer | Even header and footer |
| Hide header, keep footer | No header; odd footer | No header; odd footer instead of even |
| Keep header, hide footer | Odd header; no footer | Odd header instead of even; no footer |
| Hide both bands | Neither appears | Neither appears |

The chapter or part heading in the document body is unaffected. The limitation
changes running text or its alignment, not the displayed page counter. Identical
odd/even variants have no visible difference. These examples assume no numbering
restart. Suppression remains effective; a hidden header or footer is not restored.

Nonstandard weight handling has a separate
[documented limitation](font-embedding.md#prose-weight-fidelity).

### Font fidelity limitation

Earlier manuscript specimens rendered by this host's LibreOffice substituted
ordinary-width Iosevka Publish for Iosevka Publish Extended Bold and Extended
Italic in both DOCX and ODT. The exports retain the configured family references
and embed the Extended faces, but embedding does not guarantee that an editor
selects them. The resulting glyph widths can alter wrapping and pagination.
Use the ordinary family with the YAML `stretch` percentage when scaling is wanted.
The selection of an Extended face remains reader-dependent; its cause has
not been established. Microsoft Word behaviour remains unverified. Inspect the
result in the intended editor before relying on exact typography or pagination.

Input is limited to 32 MiB across manuscript files. Native structured content
is bounded to 50,000 blocks, 100,000 inline nodes and depth 128; contiguous prose
is not split into one node per word. Intermediate data and output are bounded
at 128 MiB. DOCX conversion starts no external writer or source reader.
Package and font limits above also apply. Destination aliases, symlinks
and nonregular files are rejected before publication. A manuscript barcode
sidecar publishes after the document. Letter files publish individually; later
failure reports previously published paths rather than rolling them back.

## ODT

ODT is now a separate [configured Pandoc export](format-odt.md). The earlier
DOCX-to-ODT experiment preserved text and merged tables but lost role typography,
title composition, page settings and spacing. That generic conversion is not
the product ODT route. The native DOCX writer serves scripts, manuscripts and letters.

## Manuscript binding gutter

**Check facing pages before printing.** In a DOCX manuscript proof,
LibreOffice placed the gutter on the opposite side from Folio's direct
PDF on some pages. The cause is unconfirmed. See the
[binding gutter check](config.md#binding-gutter).

## Manuscript signatures

`folio manuscript` writes each signature as one editable `FolioSignature`
paragraph with explicit line breaks. Word receives a request to keep
its lines together and the preceding prose with it. The editor decides
where pages break. See [signature settings](config.md#manuscript-signatures).

## History

- 1.18 (2026-12-26) Document bundled XCharter and face selection.
- 1.17 (2026-12-24) Document mirrored gutter placement in LibreOffice.

- 1.16 (2026-12-24) Describe editable manuscript signatures.

- 1.15 (2026-11-08): Add native editable script cover images, treatments and inset backdrops.

- 1.14 (2026-11-03): Preserve separator and word-internal slashes outside valid Org emphasis boundaries.
- 1.13 (2026-11-02): Span attributed-note comments across the complete source sentence or line preceding the footnote reference.
- 1.12 (2026-11-01): Add structured Org notes, exact attributed-note comment conversion and `--preserve-footnotes` across all DOCX commands.
- 1.11 (2026-10-25): Add native Org and Markdown strikethrough to script runs and footnotes.
- 1.10 (2026-10-24): Apply frontmatter visibility and typography to direct scene introductory paragraphs.
- 1.9 (2026-10-19): Preserve natural editable text baselines and reuse equivalent role styles.

- 1.8 (2026-10-19): Remove every DOCX dependency on Pandoc and document shared native parsing.

- 2026-10-19: Extend the shared native DOCX and configured ODT writers to manuscript and letter adapters.

- 1.6 (2026-10-17): Document the accepted manuscript opening-page band limitation.

- 1.5 (2026-10-16): Document manuscript and letter office output.

- 1.4 (2026-10-12): Correct Org single-asterisk bold in body text and footnotes.

- 1.3 (2026-10-12): Documented independent script frontmatter paragraph fonts and body-font fallback.

- 1.2 (2026-10-12): Add complete font embedding and permission-aware warnings.

- 1.1 (2026-10-11): Link the separate configured ODT exporter; retain DOCX behaviour.

- 1.0 (2026-10-11): Document native DOCX adoption and its supported subset.

## Publisher logo

Manuscript DOCX packages the original publisher artwork as an inline drawing at the configured bottom offset. The title and footer metadata remain editable paragraphs.
