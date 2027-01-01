Usage: folio manuscript <input>... <target> [options]

Render Markdown or org-mode prose manuscript chapters to .typ, .pdf, .docx, .odt or .epub.

Options:
  --style british|us          Manuscript preset, default british
  --title TITLE               Override manuscript title
  --subtitle SUBTITLE         Override manuscript subtitle
  --author AUTHOR             Override author name
  --attribution TEXT          Prefix author name, for example by
  --author-attribution TEXT   Compatibility alias for --attribution
  --date DATE                 Override manuscript date
  --version                   Show application version
  --wordcount WORDS           Override manuscript word count
  --contact-name NAME         Override title-page contact name
  --dry-run                   Validate inputs and print the render plan
  --preserve-footnotes        Keep attributed notes as DOCX footnotes
  -h, --help                  Show this help message

Set manuscript version metadata in source frontmatter or script.yaml.

Config:
  ~/.config/first-folio/script.yaml plus the nearest script.yaml found by
  walking from the first resolved input's directory towards HOME.

Running matter:
  Configure folio.page-header and folio.page-footer for shared script/manuscript
  headers and footers. Each supports distance-from-edge and content-padding-after.
  Former folio.manuscript.page-header/footer blocks remain manuscript-only
  overrides with deprecation warnings; higher-precedence shared settings win.
  Letters never inherit running matter.

Automatic word count:
  Set wordcount to auto in manuscript metadata or configuration. The command
  counts ordinary prose paragraphs and block quotations only. Configure the
  display with folio.manuscript.wordcount-format, for example "105,001 words"
  for an exact comma-grouped value, "105,000 words" for nearest-thousand
  rounding, or "105k words" for compact output. Invalid active examples fail
  before replacing an existing PDF, DOCX or ODT target.

Source configuration:
  The first Markdown input may provide folio: and render: frontmatter mappings.
  Properties merge recursively: presets < global files < local files < source
  < explicit CLI options. A local font size preserves the source font family.
  Later input files cannot supply another configuration layer.

Quotation and code layout (PDF, Typst, DOCX and ODT):
  Set indent, space-before and space-after under folio.manuscript.quoted-block.
  The old quote-block-indent and quoted-block-spacing keys warn and still work.
  Set folio.manuscript.code-block.font to override selected folio.mono.font
  properties for code blocks. Inline code keeps the shared font.

Editable office output:
  The target extension selects DOCX or ODT. Both parse sources natively.
  DOCX requires neither Pandoc nor Typst at any stage, including dry-run.
  ODT uses the configured Pandoc writer and does not require Typst.
  Both follow the same YAML cascade as PDF, including first-input Markdown
  frontmatter. The existing PDF/Typst source-reading dependencies are unchanged.
  Available permitted full font faces are embedded. Missing fonts warn.
  Update contents and page fields in the editor before printing. Pagination
  can differ between editors. ODT starts a new page for frontmatter/body
  number-format changes, requested resets or changed page-field structure.
  DOCX special opening pages may retain odd-page running matter on an even
  page. See the format guides for these accepted fidelity limitations.
  Exact [Name] wrote: footnotes, including the documented UTC timestamp form,
  become DOCX comments by default. --preserve-footnotes retains every note.
  PDF is unchanged and ODT always retains native footnotes.
  Output is published by rename after validation. An ISBN sidecar is published
  afterwards; a sidecar failure reports that the manuscript was already written.

Hyphenation:
  Set folio.manuscript.hyphenation to auto (follow justify), true (allow),
  or false (disable). Applies to body and quotes, including stretched text;
  code stays unhyphenated. Stretched prose uses ASCII English break points,
  preserving ligatures and kerning; inserted hyphens keep native width.
  See the configuration reference for the full limits.

External ISBN barcode SVG:
  Configure the copyright block in the local script.yaml:

    folio:
      manuscript:
        copyright:
          enabled: true
          isbn: "978-0-000000-00-2"
          isbn-barcode: file

  Then render the manuscript:

    folio manuscript manuscript.md manuscript.pdf

  This writes manuscript.barcode.svg beside manuscript.pdf.
  Use render-and-file instead of file to embed the barcode in the
  manuscript and write the external SVG.

## Byline order

Set `folio.manuscript.title-page.author-before-subtitle: true` to place the
author before the subtitle. The default is `false`. Both credits must be
visible and grouped in print. EPUB follows the selected reading order
regardless of print alignment.

Use a YAML literal block (`title: |` or `subtitle: |`) to keep line breaks
before a part label or between credits. Long lines can still wrap.

## Publisher logo

PDF, DOCX and ODT place the publisher logo horizontally centred with its lower edge at the bottom margin plus the configured upward offset. The word count retains its independent footer position. An overlap with visible word-count text stops conversion and preserves existing output. The first input determines the directory for relative paths. Omitting the path, disabling the logo or disabling the manuscript title page skips artwork loading.

```yaml
folio:
  publisher-logo:
    enabled: true
    path: art/publisher.svg  # Local PNG, JPEG or static SVG
    size: 22mm               # Longest axis, with proportions preserved
    bottom-offset: 20mm      # Raise the logo 20mm to clear a centred word count
```

## EPUB publication

Run a single file or supply several chapters in reading order.

The EPUB embeds the fonts used for part and chapter headings and title-page metadata. Set them in the usual manuscript heading and title-page font blocks. Readers retain control over the body font. See [EPUB display fonts](font-embedding.md#manuscript-epub-display-fonts).

```sh
folio manuscript 1.md 1.epub
folio manuscript part-one.org part-two.org novel.epub
```

Include the title. Folio uses the ebook edition's ISBN first, then an explicit identifier. If neither exists, Folio warns and generates a UUID from the title, subtitle, author and language. To retain that identity through metadata edits, copy the reported UUID into the identifier field. Give each edition its own identifier. Language defaults to English.

```yaml
title: The Orchard
language: en-IE
identifier: urn:example:the-orchard-ebook
folio:
  cover-image:
    enabled: true
    path: art/cover.jpg
    alt: An apple tree in winter
```

The optional cover uses the original PNG or JPEG relative to the first input. Its default description is "Cover of" followed by the resolved title. The interior publisher logo follows its own switch. Within the EPUB it appears in the reflowable title matter and follows `folio.publisher-logo.size` (22mm by default on its longest axis). The bottom offset applies to printed pages.

Visible contents follow the manuscript TOC setting. Reader navigation remains available. Part and chapter labels follow manuscript numbering. Reader settings control text size and page breaks. Running headers, footers, print page numbers and blank pages are omitted.

For reader validation, check the library cover, chapter navigation and footnote return links at two text sizes in Apple Books and a second reader. Use a KDP draft preview for Amazon import validation.

### Keep a section out of the contents

Use `## Keep reading <!-- notoc -->` in Markdown or `** Keep reading :notoc:`
in Org. The heading and its descendants stay in reading order, with their
usual numbering, links, PDF bookmarks and Office heading navigation. Generated
contents omit the branch, including the EPUB reader menu. Use `noexport` to
remove the branch from the book altogether.

### Credit contributors in the contents

Set `folio.manuscript.toc.attribution.enabled: true` in the nested YAML
configuration for PDF, Typst and EPUB. A single signature directly under
a listed part or chapter supplies its first non-empty line. Unsigned entries
stay unchanged. Multiple signatures produce a warning and no byline.
Use `prefix: ""` inside `attribution` to omit "by". The title-page prefix
and Office contents are independent.
