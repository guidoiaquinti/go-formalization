import GoLean.Html.Template.CSSLexical

namespace GoLean.Html.Template

open CSSLexical (endsWithCSSKeyword isCSSSpace)

/-- Go 1.27.0 html/template/transition.go:514–585. The result projects the
transition onto its state and consumed byte count. -/
def tCSS (bytes : List Nat) : Nat × Nat :=
  scan [] bytes
where
  scan (seen : List Nat) : List Nat → Nat × Nat
    | [] => (19, seen.length)
    | b :: rest =>
      let pos := seen.length + 1
      if b == 40 && endsWithCSSKeyword (seen.dropWhile isCSSSpace).reverse [117, 114, 108] then
        let trimmed := rest.dropWhile isCSSSpace
        let start := pos + (rest.length - trimmed.length)
        match trimmed with
        | 34 :: _ => (22, start + 1)
        | 39 :: _ => (23, start + 1)
        | _ => (24, start)
      else if b == 47 && rest.head? == some 47 then (26, pos + 1)
      else if b == 47 && rest.head? == some 42 then (25, pos + 1)
      else if b == 34 then (20, pos)
      else if b == 39 then (21, pos)
      else scan (b :: seen) rest

theorem tCSS_commentOpeners :
    tCSS [47, 47] = (26, 2) ∧ tCSS [47, 42] = (25, 2) := ⟨rfl, rfl⟩

theorem tCSS_quotedURL :
    tCSS [117, 114, 108, 32, 40, 32, 9, 34, 120] = (22, 8) := rfl

theorem tCSS_keywordBoundary :
    tCSS [109, 121, 117, 114, 108, 40] = (19, 6) := rfl

end GoLean.Html.Template
