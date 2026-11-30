namespace GoLean.Html.Template

/-- Go 1.27.0 html/template/template.go:187–211. The text parser supplies
the resulting template set. The namespace update publishes each returned tree. -/
def templateParse (check : Except ε Unit) (parseText : String → Except ε (List (String × τ)))
    (publish : σ → String → τ → σ)
    (state : σ) (source : String) : σ × Except ε Unit :=
  match check with
  | .error err => (state, .error err)
  | .ok () =>
    match parseText source with
    | .error err => (state, .error err)
    | .ok templates =>
      (templates.foldl (fun current (name, tree) => publish current name tree) state, .ok ())

theorem templateParse_blocked (err : ε)
    (parseText : String → Except ε (List (String × τ)))
    (publish : σ → String → τ → σ) (state : σ) (source : String) :
    templateParse (.error err) parseText publish state source = (state, .error err) := rfl

theorem templateParse_syntaxError (err : ε)
    (parseText : String → Except ε (List (String × τ)))
    (publish : σ → String → τ → σ) (state : σ) (source : String)
    (failed : parseText source = .error err) :
    templateParse (.ok ()) parseText publish state source = (state, .error err) := by
  simp [templateParse, failed]

theorem templateParse_publishes (parseText : String → Except ε (List (String × τ)))
    (publish : σ → String → τ → σ) (state : σ) (source : String) (trees : List (String × τ))
    (parsed : parseText source = .ok trees) :
    templateParse (.ok ()) parseText publish state source =
      (trees.foldl (fun current (name, tree) => publish current name tree) state, .ok ()) := by
  simp [templateParse, parsed]

end GoLean.Html.Template
