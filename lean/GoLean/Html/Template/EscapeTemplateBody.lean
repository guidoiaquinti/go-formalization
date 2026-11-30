import GoLean.Html.Template.ContextMetadata

namespace GoLean.Html.Template

open ContextMetadata (Context contextEq)

/-- Go 1.27.0 html/template/escape.go:700–721. The seed is written before
traversal; traversal returns speculative state and whether it called itself.
Only accepted traversal results are committed. -/
def escapeTemplateBody (seed : σ → Context → σ)
    (traverse : σ → Context → σ × Context × Bool) (commit : σ → σ → σ)
    (state : σ) (assumed : Context) : σ × Context × Bool :=
  let seeded := seed state assumed
  let (speculative, result, recursive) := traverse seeded assumed
  let accepted := result.state != 27 && (!recursive || contextEq assumed result)
  (if accepted then commit seeded speculative else seeded, result, accepted)

theorem escapeTemplateBody_error (seed : σ → Context → σ)
    (traverse : σ → Context → σ × Context × Bool) (commit : σ → σ → σ)
    (state speculative : σ) (assumed result : Context) (recursive : Bool)
    (walked : traverse (seed state assumed) assumed = (speculative, result, recursive))
    (failed : result.state = 27) :
    escapeTemplateBody seed traverse commit state assumed =
      (seed state assumed, result, false) := by
  simp [escapeTemplateBody, walked, failed]

theorem escapeTemplateBody_nonrecursive (seed : σ → Context → σ)
    (traverse : σ → Context → σ × Context × Bool) (commit : σ → σ → σ)
    (state speculative : σ) (assumed result : Context)
    (walked : traverse (seed state assumed) assumed = (speculative, result, false))
    (valid : result.state ≠ 27#8) :
    escapeTemplateBody seed traverse commit state assumed =
      (commit (seed state assumed) speculative, result, true) := by
  simp [escapeTemplateBody, walked, valid]

theorem escapeTemplateBody_recursive (seed : σ → Context → σ)
    (traverse : σ → Context → σ × Context × Bool) (commit : σ → σ → σ)
    (state speculative : σ) (assumed result : Context)
    (walked : traverse (seed state assumed) assumed = (speculative, result, true))
    (valid : result.state ≠ 27#8) :
    escapeTemplateBody seed traverse commit state assumed =
      (if contextEq assumed result then commit (seed state assumed) speculative
       else seed state assumed, result, contextEq assumed result) := by
  simp [escapeTemplateBody, walked, valid]

end GoLean.Html.Template
