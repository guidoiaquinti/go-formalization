namespace GoLean.Html.Template

/-- Go 1.27.0 html/template/escape.go:24–46. The inferred context is projected
to its optional diagnostic and whether it ends in text. The callbacks
retain the diagnostic's name and update the named template if present. -/
def topLevelEscapeTemplate (existing : Option ε) (textEnd : Bool)
    (name : String) (rename : ε → String → ε) (endError : String → ε)
    (disable : σ → String → ε → σ) (commit : σ → σ)
    (enable : σ → String → σ) (state : σ) : σ × Except ε Unit :=
  let error := match existing with
    | some err => some (rename err name)
    | none => if textEnd then none else some (endError name)
  match error with
  | some err => (disable state name err, .error err)
  | none => (enable (commit state) name, .ok ())

theorem topLevelEscapeTemplate_existing (err : ε) (textEnd : Bool)
    (name : String) (rename : ε → String → ε) (endError : String → ε)
    (disable : σ → String → ε → σ) (commit : σ → σ)
    (enable : σ → String → σ) (state : σ) :
    topLevelEscapeTemplate (some err) textEnd name rename endError disable commit enable state =
      (disable state name (rename err name), .error (rename err name)) := rfl

theorem topLevelEscapeTemplate_nonText (name : String) (rename : ε → String → ε)
    (endError : String → ε) (disable : σ → String → ε → σ) (commit : σ → σ)
    (enable : σ → String → σ) (state : σ) :
    topLevelEscapeTemplate none false name rename endError disable commit enable state =
      (disable state name (endError name), .error (endError name)) := rfl

theorem topLevelEscapeTemplate_success (name : String) (rename : ε → String → ε)
    (endError : String → ε) (disable : σ → String → ε → σ) (commit : σ → σ)
    (enable : σ → String → σ) (state : σ) :
    topLevelEscapeTemplate none true name rename endError disable commit enable state =
      (enable (commit state) name, .ok ()) := rfl

end GoLean.Html.Template
