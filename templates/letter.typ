// ABOUTME: Typst layout template for generated cover letters.
// ABOUTME: Receives validated configuration and escaped letter content from Go.
#set page(paper: "{{.Page}}", margin: (top: {{.MarginTop}}, bottom: {{.MarginBottom}}, left: {{.MarginLeft}}, right: {{.MarginRight}}))
#set text(font: "{{.Font}}", size: {{.FontSize}}, weight: {{.Weight}}, stretch: 100%, style: "{{.Style}}", tracking: {{.LetterSpacing}})
#set par(leading: 0.8em, spacing: 1.2em)

#let folio-font-role = state("folio-font-role", "role")
#let folio-display-case(casing, body) = {
  if casing == "upper" { upper(body) }
  else if casing == "lower" { lower(body) }
  else if casing == "as-written" {
    // Restore the original case within a transformed parent role.
    show regex("\p{Ll}+"): lower
    show regex("\p{Lu}+"): upper
    body
  } else { body }
}
#let folio-font-stretch(ratio, body, role: "role", casing: "") = {
  let body = folio-display-case(casing, body)
  if ratio == 100% {
    body
  } else {
    folio-font-role.update(role)
    set text(stretch: 100%, spacing: ratio)
    show regex("\\S+"): word => context {
      if folio-font-role.at(here()) != role {
        word
      } else {
        let descent = measure(text(top-edge: "baseline", word)).height
        box(baseline: descent, scale(x: ratio, y: 100%, reflow: true, word))
      }
    }
    body
    folio-font-role.update("role")
  }
}

#let mono-text(body) = text(font: "{{.MonoFont}}", size: {{.MonoFontSize}}, weight: {{.MonoWeight}}, stretch: 100%, style: "{{.MonoStyle}}", tracking: {{.MonoSpacing}})[
  #folio-font-stretch({{.MonoStretch}}{{caseArg .MonoCase}}, body, role: "mono")
]

#folio-font-stretch({{.Stretch}}{{caseArg .Case}})[

#align(right)[#block(width: auto)[#align(left)[
{{.Sender}}{{if .Contact}}
{{.Contact}}{{end}}
]]]

#v({{.SpaceAfterSender}})

{{.Recipient}}

#v({{.SpaceAfterRecipient}})

{{.Date}}

#v({{.SpaceAfterDate}})

*{{.Subject}}*

#v({{.SpaceAfterSubject}})

{{.Body}}

#v({{.SpaceBeforeClosing}})

{{.Closing}},

#v({{.SpaceBeforeSignoff}})

{{.Signoff}}
]
