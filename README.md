---
title: First Folio
version: "1.24"
last-updated: 2027-01-01
---

# First Folio

A command-line publishing tool for stage plays, submission letters, and prose manuscripts. It converts structured play sources between Org, Markdown, and Fountain, and renders scripts, letters, and manuscripts through Typst.

## Quickstart

```bash
# Convert an org-mode play to Markdown
folio convert play.org play.md

# Convert to PDF (requires Typst)
folio convert play.org play.pdf

# Also create one complete highlighted PDF per character
folio convert play.org play.pdf --character-pdfs actor-copies

# Export an editable script (no external writer required)
folio convert play.org play.docx

# Export ODT with configured typography (requires Pandoc)
folio convert play.org play.odt

# Convert to Fountain
folio convert play.org play.fountain

# Emit semantic HTML for a Hugo content fragment
folio convert play.org content/plays/play/index.html

# Output to stdout
folio convert play.org --to md

# Convert between any supported formats
folio convert play.fountain play.md
folio convert play.md play.org

# Generate letters from :letter: tagged sections
folio letter play.org              # all recipients
folio letter play.org --to Abbey   # specific recipient

# Render one or more prose manuscript chapters to PDF
folio manuscript 'chapters/ch??.md' submission.pdf
folio manuscript examples/dummy-manuscript.org manuscript.typ

# Editable manuscripts and letters
folio manuscript manuscript.md manuscript.docx
folio manuscript manuscript.org manuscript.odt
folio letter letters.org --format docx
folio letter letters.org --format odt
```

A combined Org source may keep recipient letters beneath a level-one heading
whose terminal tag group contains `letter`, such as `* Cover letters
:draft:letter:`. `folio convert` excludes that complete subtree from every
output, while `folio letter` continues to consume it. Org manuscript rendering
applies the same exclusion to each physical input before joining chapter files.

Sign a foreword with a [Markdown signature div](docs/format-manuscript-markdown.md#sign-a-foreword)
or an [Org signature block](docs/format-manuscript-org.md#sign-a-foreword).
The credit defaults to right alignment, retains deliberate line breaks and
adds no words to the automatic count. Enable [contents bylines](docs/config.md#contents-bylines)
to show **FOREWORD** *by Heloisa Prieto* while keeping the heading **FOREWORD**. See [signature typography](docs/config.md#manuscript-signatures).

Set manuscript metadata to `wordcount: auto` or `#+WORDCOUNT: auto` to count
ordinary prose and block quotations for PDF, DOCX and ODT title matter. Configure
the display with an example such as
`folio.manuscript.wordcount-format: "105,001 words"`; see the
[configuration reference](docs/config.md#automatic-manuscript-word-counts).

Org prose uses `--` for an en dash, `---` for an em dash, `...` for an
ellipsis and `\-` for a discretionary soft hyphen. Text inside `=verbatim=` or
`~code~` spans stays literal. Named Org footnotes may contain paragraphs
separated by one blank line; a new definition, a headline, two consecutive
blank lines or end of file ends the note.

DOCX export converts a footnote beginning exactly `[Name] wrote: ...` or
`[Name] wrote (YYYY-MM-DD HH:MM:SSZ): ...` into a Word comment. Ordinary notes
remain footnotes. The comment highlights the complete source sentence or line
preceding its footnote reference. Pass `--preserve-footnotes` to `convert`, `manuscript` or
`letter` to retain every DOCX note. PDF behaviour is unchanged and ODT always
retains native footnotes.

For auditions and rehearsals, `--character-pdfs DIRECTORY` is available only
with an explicit PDF file target. It creates the ordinary PDF plus one complete
script per individual character, named `TARGET-STEM-CHARACTER-SLUG.pdf`.
Matching cues, parentheticals, dialogue and deterministically named directions
use the existing pale-yellow highlight. Compound cues select every named actor;
`ALL` and `EVERYONE` select every actor without creating collective files.
These are complete scripts, not redacted sides. Rendering time grows linearly
with the cast size.

## Installation

```bash
make install    # symlinks folio to ~/.local/bin/
make uninstall  # removes the symlink
```

Homebrew installation uses the maintained tap:

```bash
brew install tigger-developer/tap/first-folio
```

### Publishing a release

From a committed checkout, `make release` runs the regression suite, creates the
next patch tag, pushes the branch and that tag, then updates and pushes the
Homebrew formula with the archive URL and SHA-256 checksum. Go, Typst and Pandoc
and the contributor prerequisites below, including `govulncheck`, must be installed for the release checks. The tap checkout must be clean, current
and configured with an authenticated, writable upstream. SSH remotes can use
the same GitHub access as the source repository; an HTTPS clone needs separate
HTTPS credentials.

`HOMEBREW_TAP_DIR` selects the tap checkout; its default is
`~/code/tigoss/homebrew-tap`. `RELEASE_VERSION` can select an explicit tag:

```bash
make release RELEASE_VERSION=v0.4.16 HOMEBREW_TAP_DIR=/path/to/homebrew-tap
```

Only `SKIP_TESTS=1` skips the release test prerequisite and prints a notice;
unset or `0` runs it. The updated local `homebrew/Formula/first-folio.rb` remains
available to review and commit after publication. If publication fails after
tagging, preserve that tag. If the tap commit already exists, retry its push
from the tap checkout. Otherwise retry the formula step:

```bash
go run ./cmd/update-homebrew --publish-tap /path/to/homebrew-tap 0.4.16
```

### Dependencies

- **Go 1.26+** (build only; Homebrew installs a compiled binary)
- **Typst** (required only for PDF output)
- **Pandoc** supplies the EPUB 3 and ODT writers and supports the manuscript PDF/Typst route. DOCX uses the native writer.

Iosevka Publish, a customized Iosevka family, is bundled with the executable
under the [SIL Open Font Licence](fonts/iosevka-publish/LICENSE.md). US script
PDFs use it by default, with regular-weight speaker cues starting at a fixed
left indent. Manuscript inline and block code also default to this family. No separate font installation is needed for
PDF output. Font choices and speaker alignment remain YAML settings; explicit
role overrides take precedence.

DOCX and ODT exports [embed complete available font faces](docs/font-embedding.md),
including bundled Iosevka Publish and XCharter, where editable embedding is permitted.
Select `family: XCharter` for Roman, Italic, Bold and Bold Italic without
installing fonts. Folio ships these faces under the
[Bitstream terms](fonts/xcharter/LICENSE.txt) and excludes both slanted variants.
Missing or restricted fonts produce warnings and retain their font-name references.
Standalone `.typ` files still require fonts on the compiling host.

## Supported Formats

| Format | Read | Write | Schema |
|--------|------|-------|--------|
| Org-mode | Yes | Yes | [docs/format-org.md](docs/format-org.md) |
| Markdown | Yes | Yes | [docs/format-markdown.md](docs/format-markdown.md) |
| Fountain | Yes | Yes | [docs/format-fountain.md](docs/format-fountain.md) |
| Semantic HTML fragment | - | Yes | [docs/format-html.md](docs/format-html.md) |
| PDF (via Typst) | - | Yes | - |
| DOCX script, manuscript or letter | - | Yes | [Support and limitations](docs/format-docx.md) |
| ODT script, manuscript or letter | - | Yes | [Support and limitations](docs/format-odt.md) |
| Manuscript Markdown | Yes | - | [docs/format-manuscript-markdown.md](docs/format-manuscript-markdown.md) |
| Manuscript org-mode | Yes | - | [docs/format-manuscript-org.md](docs/format-manuscript-org.md) |

Org-mode uses heading levels to encode play structure. Markdown uses headers, bold, and italic conventions. Fountain follows the [Fountain spec](https://fountain.io/syntax). See the schema docs for full element mappings, and [docs/formats.md](docs/formats.md) for the event stream and fidelity matrix.

**Intro sections** (Synopsis, Setting, Scene List, etc.) are automatically distinguished from the play proper. Any headers and prose before the first character dialogue are treated as intro material and can be toggled on/off via `render.frontmatter` in config.

## Canonical Examples

DOCX and ODT export editable script tables, paragraphs and footnotes with
documented layout compromises. DOCX uses its native writer; ODT uses Pandoc
with generated styles from the resolved configuration. See
[DOCX export](docs/format-docx.md) and [ODT export](docs/format-odt.md).

Each format has a complete reference example demonstrating all supported features:

- [about-time.org](about-time.org) --- org-mode (master authoring format, includes cover letter structure)
- [one-day.md](one-day.md) --- Markdown
- [one-day.fountain](one-day.fountain) --- Fountain

## Configuration

First Folio reads configuration from `script.yaml` files. It never creates or modifies config files.

```yaml
# ~/.config/first-folio/script.yaml or the nearest project ancestor

date: "2026-04-26"
version: "Draft v3"

folio:
  font:
    family: EB Garamond
    size: 11pt
  mono:
    font:
      family: Iosevka Publish
      size: 9pt
  page: a4
```

Configuration is merged by key. Every typography role uses the same `font` block, including optional `case: upper`, `lower`, or `as-written`. Casing affects displayed text and preserves source metadata. An omitted case inherits the enclosing font setting and defaults to the original spelling. For example, `folio.manuscript.title-page.author.font.case: upper` displays Taḋg Paul as TAḊG PAUL; partial blocks inherit from the same role in lower layers. Script introduction paragraphs also inherit omitted properties from `folio.font`; override them independently with `folio.positioning.frontmatter.paragraph.font`. In descending precedence: CLI overrides, supported source-document configuration, the nearest local style-specific file, the nearest local `script.yaml`, the global style-specific file, global `script.yaml`, the selected built-in style overlay, and the shared British built-in base. Scripts support source configuration in Markdown YAML and dotted Org frontmatter; manuscripts support it in the first Markdown input. The same winning configuration feeds every output route for that mode. Local discovery starts at the source directory and walks towards HOME; the nearest `script.yaml` wins. Documented top-level metadata and `render` keys may be shared with Yapper. The `folio:` block belongs exclusively to First Folio; a top-level `yapper:` block belongs exclusively to Yapper and is ignored by First Folio.

The British base uses Libertinus Sans for proportional script, letter and
manuscript typography. Role-specific blocks may override it through the same
cascade.

Inline code and supported code blocks use shared `folio.mono.font` typography in scripts, letters and manuscripts. The former `folio.manuscript.mono.font` path remains compatible but emits a deprecation warning. PDF output applies configured stretch geometrically from the normal-width face for every font role; DOCX and ODT retain native editable scaling.

See [docs/config.md](docs/config.md) for the configuration reference and [examples/script.yaml.example](examples/script.yaml.example) for an annotated example.

Running headers and footers for scripts and manuscripts use `folio.page-header` and `folio.page-footer`, including configurable typography, format strings, edge distance and body clearance. In actor copies, `[character]` expands to the primary character name while `[title]` remains the script title; ordinary output expands `[character]` to empty text. Letters do not inherit running matter. Former manuscript-local header/footer blocks remain supported with deprecation warnings in manuscript mode; see [shared running matter](docs/config.md#shared-running-matter-foliopage-header-and-foliopage-footer).

For page-limited script submissions, set `folio.title-page.enabled: false` to place the title-page items above the script on its first content page instead of using a separate title page. `folio.title-page.skip-header` and `skip-footer` default to `true`, hiding running matter on that first page while retaining it on later pages. Set either to `false` to allow its enabled shared role on page 1. Manuscript title-page settings remain independent. See [compact script titles and first-page running matter](docs/config.md#compact-script-title-block).

Dedicated script PDF and DOCX title pages can use a source-relative PNG or JPEG through
`folio.cover-image`. Background images proportionally cover and centre-crop the
page; insets use a configured longest-axis size and support live title text as
an overlay or in bounded regions above and below the image. Optional image
treatment, localized blur, wash, overlay padding, post-placement dodge
clearance, an optional bottom-centre author metadata slot and Superscale preprocessing are
documented under [script cover images](docs/config.md#script-cover-images-foliocover-image).
In dodge mode, a title-position percentage anchors the centre of each movable
text group within its available region before minimum image clearance is applied.
An inset may also retain its sharp PNG artwork over either a full-bleed blurred
JPEG derivative of the original image or an exact solid colour. The backdrop
JPEG uses a fixed quality of 85. Explicit light/dark
wash treatment selects page-wide text contrast while localized overlay
treatment remains authoritative inside its own regions.
DOCX embeds the prepared assets in the package, uses native page-relative
drawings and keeps every title role editable. ODT, standalone Typst, compact
script titles, manuscripts and letters reject this configuration until their
separate format work is delivered.

## Project Structure

| Path | Purpose |
|------|---------|
| `cmd/folio/` | Single Go CLI entry point |
| `internal/app/` | Public command dispatch and integration |
| `internal/config/` | Shared layered YAML configuration |
| `internal/play/` | Stage-play model, parsers, and text emitters |
| `internal/source/` | Shared native source recognition and structured office prose parsing |
| `internal/letter/` | Cover-letter parser and renderer |
| `internal/manuscript/` | Go manuscript parsing, config, and Typst rendering |
| `internal/office/` | Shared native DOCX and configured ODT writers, mode adapters and font packaging |
| `templates/` | File-backed Typst templates |
| `examples/` | Annotated config example |
| `docs/` | Format schemas, config reference, vision |

## Running Tests

### Contributor prerequisites

The regression suite requires Go, Typst, Pandoc, LibreOffice (`soffice`) and
Poppler's `pdftotext`, `pdftohtml` and `pdftoppm` on `PATH`. `make test` checks
these dependencies and fails with the missing executable's name. Normal
`make release` runs this suite too. LibreOffice and Poppler are test tools;
ordinary DOCX/ODT conversion does not invoke them. The Office regression
suite and the [manuscript byline order](docs/config.md#manuscript-byline-order)
tests each run in a separate mandatory pass alongside the remaining tests.
Each pass allows 20 minutes per Go package.
Each Office subprocess retains its 120-second deadline.

Office regressions refresh native fields in isolated LibreOffice profiles,
export PDFs and measure font, spacing, numbering and contents evidence. They
do not replace editing and save/reopen validation in the intended application.
The labelled fixtures and YAML checklist live in
[`testdata/prose-office`](testdata/prose-office/EXPECTATIONS.md).

The ticket-scoped full-novel acceptance test runs separately from `make test`:

```bash
go test -tags folio_acceptance ./internal/app -run '^TestAT063_1_' -count=1 -timeout=150m -v
```

It generates equivalent Markdown and Org novels with 10,000 varied-length
Unicode paragraphs and 50 chapters, converts each to DOCX and ODT, refreshes native fields in an isolated
LibreOffice profile and checks the complete rendered content. Set
`FOLIO_W063_ACCEPTANCE_DIR` to an OS-allocated temporary directory to retain the
labelled documents, PDFs, measurements and selected page images for user tests.
Word and LibreOffice editing, save and reopen remain human validation.

```bash
make test   # Go unit, integration, Typst, and PDF regression suite
make lint   # Go static analysis
make vulncheck # Go dependency and reachable-code vulnerability gate
```

## Documentation

- [Source schemas](schema/README.md) - script, screenplay, manuscript, and letter definitions with source examples
- [Vision](docs/vision.md) - project goals, supported formats, and direction of travel
- [Architecture](docs/ARCHITECTURE.md) - Go runtime, document models, configuration, and rendering boundaries
- [Configuration](docs/config.md) - config schema, precedence, shared keys, migration
- [Formats](docs/formats.md) - format overview, event stream, and fidelity matrix
	- [Semantic HTML](docs/format-html.md) - versioned script fragment for Hugo integration
  - [Org-mode](docs/format-org.md) - org-mode play format schema
  - [Markdown](docs/format-markdown.md) - Markdown play format schema
  - [Fountain](docs/format-fountain.md) - Fountain format schema and fidelity analysis
  - [Markdown manuscript](docs/format-manuscript-markdown.md) - prose manuscript Markdown contract
  - [Org manuscript](docs/format-manuscript-org.md) - prose manuscript org-mode contract

## Documentation History

- 1.24 (2027-01-01) Document separate Office and byline rendering test passes.
- 1.23 (2027-01-01) Document optional contents bylines from signatures.
- 1.22 (2026-12-26) Document bundled XCharter and face selection.
- 1.21 (2026-12-24) Link manuscript signature syntax and layout.

- 1.20 (2026-11-08): Document native editable DOCX title images and prepared inset backdrops.

- 1.19 (2026-11-08): Clarify centre-anchor semantics for title-position percentages in dodge layouts.

- 1.18 (2026-11-07): Document the fixed-quality JPEG derivative used for blurred inset-cover backdrops.

- 1.17 (2026-11-07): Document full-bleed image and solid backdrops for inset script PDF title covers.

- 1.16 (2026-11-07): Document source-document configuration above local YAML for every applicable output route.

- 1.15 (2026-11-07): Align British font documentation and the annotated configuration example with the current image conventions.

- 1.14 (2026-11-07): Document source-relative cover images for dedicated script PDF title pages and the deferred output formats.

- 1.13 (2026-10-24): Document shared monospace typography and application-wide geometric PDF stretch.

- 1.12 (2026-10-19): Document native office source parsing and separate novel-scale acceptance.

- 2026-10-19: Extend the shared native DOCX and configured ODT writers to manuscript and letter adapters.

- 1.10 (2026-10-18): State the rendered suite's aggregate package deadline.

- 1.9 (2026-10-16): Add manuscript/letter office commands and rendered regression prerequisites.

- 1.8 (2026-10-12): Documented independent script frontmatter paragraph fonts and body-font fallback.

- 1.7 (2026-10-12): Document font embedding in editable DOCX and ODT exports.

- 1.6 (2026-10-12): Document bundled Iosevka Publish fonts and US script defaults.

- 1.5 (2026-10-11): Documented gated Homebrew publication, configurable tap checkout and partial-release recovery.

- 1.2 (2026-10-07): Documented compact script first-page title blocks and running-matter suppression for page-limited submissions.

- 1.1 (2026-10-07): Documented shared script/manuscript running matter and manuscript-local migration.

## Licence

MIT - Copyright Tadhg O'Brien

## Acknowledgements

- Historical dependency: [YAML::Tiny](https://metacpan.org/pod/YAML::Tiny) v1.76 was embedded before the Go migration and was removed with the Perl runtime in issue #10.

## Publisher logo

Manuscript title pages can include a centred publisher logo in PDF, DOCX and ODT. See [manuscript configuration](docs/folio-manuscript-help.md#publisher-logo).

## EPUB publication

Publish a reflowable EPUB 3 book from Org or Markdown with `folio manuscript 1.md 1.epub`. Supply a title. Folio generates an identifier when the ebook has none. See [EPUB metadata and artwork](docs/folio-manuscript-help.md#epub-publication).
