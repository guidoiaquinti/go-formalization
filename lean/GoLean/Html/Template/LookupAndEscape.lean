namespace GoLean.Html.Template

inductive LookupEscapeError (ε : Type) where
  | undefined
  | incomplete
  | outOfSync
  | escaping (err : ε)

/-- Go 1.27.0 html/template/template.go:146–168. The Boolean records the
namespace execution guard. The error from a fresh escape accompanies the
selected target, unlike a cached error. -/
def lookupAndEscapeTemplate (target : Option τ) (cached : Option (Except ε Unit))
    (complete inSync : Bool) (escape : τ → Except ε Unit) :
    Bool × Option τ × Except (LookupEscapeError ε) Unit :=
  match target with
  | none => (true, none, .error .undefined)
  | some tmpl =>
    match cached with
    | some (.error err) => (true, none, .error (.escaping err))
    | _ =>
      if !complete then (true, none, .error .incomplete)
      else if !inSync then (true, none, .error .outOfSync)
      else
        match cached with
        | some _ => (true, some tmpl, .ok ())
        | none => (true, some tmpl, (escape tmpl).mapError LookupEscapeError.escaping)

theorem lookupAndEscapeTemplate_cachedError (target : τ) (err : ε)
    (complete inSync : Bool) (escape : τ → Except ε Unit) :
    lookupAndEscapeTemplate (some target) (some (.error err)) complete inSync escape =
      (true, none, .error (.escaping err)) := rfl

theorem lookupAndEscapeTemplate_freshError (target : τ) (err : ε)
    (escape : τ → Except ε Unit) (failed : escape target = .error err) :
    lookupAndEscapeTemplate (some target) none true true escape =
      (true, some target, .error (.escaping err)) := by
  simp [lookupAndEscapeTemplate, failed, Except.mapError]

theorem lookupAndEscapeTemplate_cachedSuccess (target : τ) (escape : τ → Except ε Unit) :
    lookupAndEscapeTemplate (some target) (some (.ok ())) true true escape =
      (true, some target, .ok ()) := rfl

end GoLean.Html.Template
