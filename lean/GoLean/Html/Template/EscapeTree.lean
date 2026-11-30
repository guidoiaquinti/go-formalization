namespace GoLean.Html.Template

inductive TreeError where
  | missing
  | incomplete

/-- Go 1.27.0 html/template/escape.go:638–675. The name in the result also
identifies the key marked called. Lookup, cloning, and context propagation
are supplied by the caller. The optional tree is a newly derived entry. -/
def escapeTree (name derivedName : String) (cached : Option κ) (mentioned : Bool)
    (lookup : String → Option τ) (derive : String → τ → τ) (compute : τ → κ) :
    String × Option τ × Except TreeError κ :=
  match cached with
  | some out => (derivedName, none, .ok out)
  | none =>
    match lookup name with
    | none => (derivedName, none, .error (if mentioned then .incomplete else .missing))
    | some original =>
      if derivedName == name then (derivedName, none, .ok (compute original))
      else
        match lookup derivedName with
        | some existing => (derivedName, none, .ok (compute existing))
        | none =>
          let copy := derive derivedName original
          (derivedName, some copy, .ok (compute copy))

theorem escapeTree_cached (name key : String) (out : κ) (mentioned : Bool)
    (lookup : String → Option τ) (derive : String → τ → τ) (compute : τ → κ) :
    escapeTree name key (some out) mentioned lookup derive compute =
      (key, none, .ok out) := rfl

theorem escapeTree_missing (name key : String) (mentioned : Bool)
    (lookup : String → Option τ) (derive : String → τ → τ) (compute : τ → κ)
    (absent : lookup name = none) :
    escapeTree name key none mentioned lookup derive compute =
      (key, none, .error (if mentioned then .incomplete else .missing)) := by
  simp [escapeTree, absent]

theorem escapeTree_reuses (name key : String) (mentioned : Bool)
    (lookup : String → Option τ) (derive : String → τ → τ) (compute : τ → κ)
    (original existing : τ) (different : key ≠ name)
    (found : lookup name = some original) (derivedFound : lookup key = some existing) :
    escapeTree name key none mentioned lookup derive compute =
      (key, none, .ok (compute existing)) := by
  simp [escapeTree, different, found, derivedFound]

theorem escapeTree_derives (name key : String) (mentioned : Bool)
    (lookup : String → Option τ) (derive : String → τ → τ) (compute : τ → κ)
    (original : τ) (different : key ≠ name)
    (found : lookup name = some original) (absent : lookup key = none) :
    escapeTree name key none mentioned lookup derive compute =
      (key, some (derive key original), .ok (compute (derive key original))) := by
  simp [escapeTree, different, found, absent]

end GoLean.Html.Template
