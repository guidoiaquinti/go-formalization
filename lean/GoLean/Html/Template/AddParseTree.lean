namespace GoLean.Html.Template

/-- Go 1.27.0 html/template/template.go:218–236. The text-template operation
returns the associated text handle and effective tree. The HTML association
uses both returned values and the receiver's namespace. -/
def addParseTree (check : Except ε Unit) (addText : String → τ → Except ε (β × τ))
    (publish : σ → String → (β × τ) → σ)
    (state : σ) (name : String) (tree : τ) : σ × Except ε (β × τ) :=
  match check with
  | .error err => (state, .error err)
  | .ok () =>
    match addText name tree with
    | .error err => (state, .error err)
    | .ok installed => (publish state name installed, .ok installed)

theorem addParseTree_blocked (err : ε)
    (addText : String → τ → Except ε (β × τ)) (publish : σ → String → (β × τ) → σ)
    (state : σ) (name : String) (tree : τ) :
    addParseTree (.error err) addText publish state name tree = (state, .error err) := rfl

theorem addParseTree_publishesEffectiveTree
    (addText : String → τ → Except ε (β × τ)) (publish : σ → String → (β × τ) → σ)
    (state : σ) (name : String) (tree effective : τ) (text : β)
    (added : addText name tree = .ok (text, effective)) :
    addParseTree (.ok ()) addText publish state name tree =
      (publish state name (text, effective), .ok (text, effective)) := by
  simp [addParseTree, added]

end GoLean.Html.Template
