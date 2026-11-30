namespace GoLean.Html.Template

/-- Go 1.27.0 html/template/escape.go:602–625. Shared effects are threaded
separately from speculative edits. The merge callback supplies the ordered
map copies and edit insertion, including any failure during insertion. -/
def escapeListConditionally (prepare : σ → ω)
    (traverse : σ → ω → κ → σ × ω × κ)
    (filter : Option (σ → ω → κ → σ × ω × Bool))
    (merge : σ → ω → ρ) (discard : σ → ρ) (state : σ) (start : κ) : ρ × κ × Bool :=
  let (shared, trial, result) := traverse state (prepare state) start
  let (shared, trial, accepted) :=
    match filter with
    | none => (shared, trial, false)
    | some choose => choose shared trial result
  (if accepted then merge shared trial else discard shared, result, accepted)

theorem escapeListConditionally_noFilter (prepare : σ → ω)
    (traverse : σ → ω → κ → σ × ω × κ) (merge : σ → ω → ρ) (discard : σ → ρ)
    (state shared : σ) (trial : ω) (start result : κ)
    (walked : traverse state (prepare state) start = (shared, trial, result)) :
    escapeListConditionally prepare traverse none merge discard state start =
      (discard shared, result, false) := by
  simp [escapeListConditionally, walked]

theorem escapeListConditionally_filter (prepare : σ → ω)
    (traverse : σ → ω → κ → σ × ω × κ) (filter : σ → ω → κ → σ × ω × Bool)
    (merge : σ → ω → ρ) (discard : σ → ρ)
    (state shared filtered : σ) (trial chosen : ω) (start result : κ) (accepted : Bool)
    (walked : traverse state (prepare state) start = (shared, trial, result))
    (decided : filter shared trial result = (filtered, chosen, accepted)) :
    escapeListConditionally prepare traverse (some filter) merge discard state start =
      (if accepted then merge filtered chosen else discard filtered, result, accepted) := by
  simp [escapeListConditionally, walked, decided]

end GoLean.Html.Template
