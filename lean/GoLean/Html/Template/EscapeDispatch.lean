namespace GoLean.Html.Template

inductive EscapeNode where
  | action | breakNode | comment | continueNode | ifNode | list | range | template | text | withNode
  | unsupported
  deriving Repr

/-- Go 1.27.0 html/template/escape.go:137–163. Delegated handlers take a
node kind. The jump callback represents attaching node identity and
recording the original context. -/
def escaperEscape (delegate : EscapeNode → σ → κ → σ × κ)
    (recordJump : Bool → σ → κ → σ) (dead : κ)
    (node : EscapeNode) (state : σ) (context : κ) : Except Unit (σ × κ) :=
  match node with
  | .comment => .ok (state, context)
  | .breakNode => .ok (recordJump true state context, dead)
  | .continueNode => .ok (recordJump false state context, dead)
  | .unsupported => .error ()
  | other => .ok (delegate other state context)

theorem escaperEscape_jumps (delegate : EscapeNode → σ → κ → σ × κ)
    (record : Bool → σ → κ → σ) (dead context : κ) (state : σ) :
    escaperEscape delegate record dead .breakNode state context =
      .ok (record true state context, dead) ∧
    escaperEscape delegate record dead .continueNode state context =
      .ok (record false state context, dead) := ⟨rfl, rfl⟩

theorem escaperEscape_comment (delegate : EscapeNode → σ → κ → σ × κ)
    (record : Bool → σ → κ → σ) (dead context : κ) (state : σ) :
    escaperEscape delegate record dead .comment state context = .ok (state, context) := rfl

theorem escaperEscape_unsupported (delegate : EscapeNode → σ → κ → σ × κ)
    (record : Bool → σ → κ → σ) (dead context : κ) (state : σ) :
    escaperEscape delegate record dead .unsupported state context = .error () := rfl

end GoLean.Html.Template
