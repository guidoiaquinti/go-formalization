namespace GoLean.Html.Template

/-- Go 1.27.0 html/template/escape.go:678–696. Each body pass threads
the escaper state, including assumptions recorded by unsuccessful passes. -/
def computeOutCtx (body : σ → κ → σ × κ × Bool) (isError : κ → Bool)
    (outputError : κ) (state : σ) (initial : κ) : σ × κ :=
  let (state, first, accepted) := body state initial
  if accepted then (state, first)
  else
    let (state, second, accepted) := body state first
    if accepted then (state, second)
    else if isError first then (state, first)
    else (state, outputError)

theorem computeOutCtx_first (body : σ → κ → σ × κ × Bool) (isError : κ → Bool)
    (state next : σ) (initial first outputError : κ)
    (accepted : body state initial = (next, first, true)) :
    computeOutCtx body isError outputError state initial = (next, first) := by
  simp [computeOutCtx, accepted]

theorem computeOutCtx_retry (body : σ → κ → σ × κ × Bool) (isError : κ → Bool)
    (state next final : σ) (initial first second outputError : κ)
    (rejected : body state initial = (next, first, false))
    (accepted : body next first = (final, second, true)) :
    computeOutCtx body isError outputError state initial = (final, second) := by
  simp [computeOutCtx, rejected, accepted]

theorem computeOutCtx_failed (body : σ → κ → σ × κ × Bool) (isError : κ → Bool)
    (state next final : σ) (initial first second outputError : κ)
    (rejected : body state initial = (next, first, false))
    (rejectedAgain : body next first = (final, second, false)) :
    computeOutCtx body isError outputError state initial =
      (final, if isError first then first else outputError) := by
  cases h : isError first <;> simp [computeOutCtx, rejected, rejectedAgain, h]

end GoLean.Html.Template
