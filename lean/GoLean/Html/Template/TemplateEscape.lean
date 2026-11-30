namespace GoLean.Html.Template

/-- Go 1.27.0 html/template/template.go:97–112. The Boolean records
the namespace guard. Returning the cache separately exposes whether a fresh
escape updated it. -/
def templateEscape (cache : Option (Except ε Unit)) (hasTree : Bool)
    (incomplete : ε) (escape : Unit → Except ε Unit) :
    Bool × Option (Except ε Unit) × Except ε Unit :=
  match cache with
  | some result => (true, cache, result)
  | none =>
    if hasTree then
      let result := escape ()
      (true, some result, result)
    else (true, none, .error incomplete)

theorem templateEscape_cached (result : Except ε Unit) (hasTree : Bool)
    (incomplete : ε) (escape : Unit → Except ε Unit) :
    templateEscape (some result) hasTree incomplete escape =
      (true, some result, result) := rfl

theorem templateEscape_incomplete (incomplete : ε) (escape : Unit → Except ε Unit) :
    templateEscape none false incomplete escape = (true, none, .error incomplete) := rfl

theorem templateEscape_fresh (incomplete : ε) (escape : Unit → Except ε Unit) :
    templateEscape none true incomplete escape =
      (true, some (escape ()), escape ()) := rfl

end GoLean.Html.Template
