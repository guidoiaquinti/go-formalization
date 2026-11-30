namespace GoLean.Html.Template

inductive CommitStage where
  | functions
  | derived
  | actions
  | templates
  | text
  | reset
  deriving Repr, DecidableEq

/-- Go 1.27.0 html/template/escape.go:923–950. Each stage returns its
post-state even on failure. A failed stage prevents the remaining stages. -/
def escaperCommit (apply : σ → CommitStage → σ × Except ε Unit) (initial : σ) :
    σ × Except ε Unit :=
  go initial [.functions, .derived, .actions, .templates, .text, .reset]
where
  go (state : σ) : List CommitStage → σ × Except ε Unit
    | [] => (state, .ok ())
    | stage :: rest =>
      match apply state stage with
      | (next, .ok ()) => go next rest
      | (next, .error err) => (next, .error err)

theorem escaperCommit_abortDerived (apply : σ → CommitStage → σ × Except ε Unit)
    (initial registered failed : σ) (err : ε)
    (functions : apply initial .functions = (registered, .ok ()))
    (derived : apply registered .derived = (failed, .error err)) :
    escaperCommit apply initial = (failed, .error err) := by
  simp [escaperCommit, escaperCommit.go, functions, derived]

theorem escaperCommit_complete (apply : σ → CommitStage → σ × Except ε Unit)
    (initial registered added actions calls text reset : σ)
    (functions : apply initial .functions = (registered, .ok ()))
    (derived : apply registered .derived = (added, .ok ()))
    (actionEdits : apply added .actions = (actions, .ok ()))
    (callEdits : apply actions .templates = (calls, .ok ()))
    (textEdits : apply calls .text = (text, .ok ()))
    (cleared : apply text .reset = (reset, .ok ())) :
    escaperCommit apply initial = (reset, .ok ()) := by
  simp [escaperCommit, escaperCommit.go, functions, derived, actionEdits,
    callEdits, textEdits, cleared]

end GoLean.Html.Template
