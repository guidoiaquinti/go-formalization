namespace GoLean.Html.Template

/-- Go 1.27.0 html/template/escape.go:522–558. The two jump mergers use
the records collected during their respective traversals. The speculative
callback represents the second traversal with speculative edits discarded. -/
def escapeBranch (isRange : Bool) (start : κ)
    (body other speculative : κ → Except ε κ)
    (jumpsFirst jumpsSecond : κ → Except ε κ)
    (merge : Except ε κ → Except ε κ → Except ε κ)
    (reentryError : ε → ε) : Except ε κ :=
  let first := body start
  if isRange then do
    let current ← first >>= jumpsFirst
    let merged ← (merge (.ok current) (speculative current)).mapError reentryError
    let final ← jumpsSecond merged
    merge (.ok final) (other start)
  else merge first (other start)

theorem escapeBranch_singlePass (start : κ) (body other trial first second : κ → Except ε κ)
    (merge : Except ε κ → Except ε κ → Except ε κ) (annotate : ε → ε) :
    escapeBranch false start body other trial first second merge annotate =
      merge (body start) (other start) := rfl

theorem escapeBranch_rangeBodyError (start : κ) (err : ε)
    (other trial first second : κ → Except ε κ)
    (merge : Except ε κ → Except ε κ → Except ε κ) (annotate : ε → ε) :
    escapeBranch true start (fun _ => .error err) other trial first second merge annotate =
      .error err := rfl

theorem escapeBranch_rangeReentryError (start once : κ) (err : ε)
    (other trial second : κ → Except ε κ)
    (merge : Except ε κ → Except ε κ → Except ε κ) (annotate : ε → ε)
    (failed : merge (.ok once) (trial once) = .error err) :
    escapeBranch true start (fun _ => .ok once) other trial Except.ok second merge annotate =
      .error (annotate err) := by
  change (do
    let result ← (merge (.ok once) (trial once)).mapError annotate
    let final ← second result
    merge (.ok final) (other start)) = _
  rw [failed]
  rfl

end GoLean.Html.Template
