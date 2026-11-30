import GoLean.Html.Template.Join

namespace GoLean.Html.Template

open ContextMetadata (Context)

/-- Go 1.27.0 html/template/escape.go:561–581. The join callback returns
a context or its diagnostic. Each jump is paired with its source line. -/
def joinRange (merge : Context → Context → Except String Context)
    (initial : Context) (breaks continues : List (Context × Nat)) :
    Except (Nat × String) Context := do
  let next ← phase "at range loop break: " initial breaks
  phase "at range loop continue: " next continues
where
  phase (label : String) (current : Context) (jumps : List (Context × Nat)) :=
    jumps.foldlM (fun c (next, line) =>
      match merge c next with
      | .ok joined => .ok joined
      | .error description => .error (line, label ++ description)) current

theorem joinRange_empty (merge : Context → Context → Except String Context)
    (initial : Context) : joinRange merge initial [] [] = .ok initial := rfl

theorem joinRange_breakError (merge : Context → Context → Except String Context)
    (initial next : Context) (line : Nat) (rest continues : List (Context × Nat))
    (description : String) (failed : merge initial next = .error description) :
    joinRange merge initial ((next, line) :: rest) continues =
      .error (line, "at range loop break: " ++ description) := by
  simp only [joinRange, joinRange.phase, List.foldlM_cons, failed]
  rfl

theorem joinRange_continueError (merge : Context → Context → Except String Context)
    (initial afterBreak next : Context) (breakLine continueLine : Nat)
    (rest : List (Context × Nat)) (description : String)
    (merged : merge initial afterBreak = .ok afterBreak)
    (failed : merge afterBreak next = .error description) :
    joinRange merge initial [(afterBreak, breakLine)] ((next, continueLine) :: rest) =
      .error (continueLine, "at range loop continue: " ++ description) := by
  simp only [joinRange, joinRange.phase, List.foldlM_cons, List.foldlM_nil, merged]
  simp [Bind.bind, Except.bind, Pure.pure, Except.pure, failed] <;> rfl

end GoLean.Html.Template
