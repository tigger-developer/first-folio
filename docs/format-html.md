---
title: Semantic HTML Script Export
version: "0.1"
last-updated: 2026-12-09
---

# Semantic HTML Script Export

`folio convert` can emit one presentation-independent HTML fragment for use in
a Hugo content file or template pipeline:

```bash
folio convert play.org content/plays/play/index.html
folio convert play.org --to html
folio convert play.md play.html --style us
```

The first form infers HTML from the target extension and publishes through a
same-directory staged rename. The second writes only the completed fragment to
standard output. Diagnostics remain on standard error. Org, Markdown and
Fountain are accepted inputs; HTML is export-only.

## Fragment contract

The root is `article.folio-script` with `data-folio-html="1"` and the resolved
`data-style`. Version 1 distinguishes metadata, cast, introductions, acts,
scenes, directions or screenplay action, speeches, cues, speakers,
parentheticals, dialogue, props, transitions and public notes through `folio-*`
classes. The exact element and class contract is additive within version 1;
incompatible changes require a new `data-folio-html` value.

Source emphasis becomes semantic `strong`, `em`, `del`, `code` and underline
markup. Org underline uses `mark.folio-highlight`, matching First Folio's
editorial-highlight meaning. Explicit source line breaks become `br` elements.
All source text and attributes are escaped before serialization.

Referenced public footnotes are numbered by first use. Repeated references have
unique anchors and the one definition links back to every occurrence. Exact
reviewer notes beginning `[Name] wrote: ...` or
`[Name] wrote (YYYY-MM-DD HH:MM:SSZ): ...` are omitted with their references.
Unreferenced definitions are also omitted. Missing or recursive references fail
the conversion before file publication or standard-output emission.

## Publication boundary

The fragment deliberately contains no `html`, `head` or `body` shell, CSS,
JavaScript, inline styles, comments, source paths or configuration dumps. The
Hugo theme owns presentation and the enclosing document. The ordinary
`render.stage-directions`, `render.frontmatter`, `render.footnotes`,
`render.character-table` and `render.transitions` switches apply before HTML
emission. Org `:noexport:` and `:letter:` subtrees use the same parser exclusion
boundary as every other `folio convert` output.

Current Hugo releases deny HTML page-resource content by default. A site that
reads the generated fragment through `.Page.Resources` must opt into that media
type explicitly in its own security policy:

```yaml
security:
  allowContent:
    - "! ^text/org$"
```

This retains the default Org-content denial while removing Hugo's separate HTML
denial; a positive `text/html` entry alone would replace the permissive default
and unexpectedly block ordinary Markdown. The exception does not authorize
executable content. Render the resource through `safeHTML` only after First
Folio has generated it, because the fragment contract excludes scripts, styles
and raw unescaped source text.
