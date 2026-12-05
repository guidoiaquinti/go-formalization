namespace GoLean.Go.Types.ArgErrPos

structure CallSpan where
  start : Nat
  highlight : Nat
  finish : Nat

/-- Go 1.27.0, go/types/util.go:47 and errors.go:283–289.
For a parsed call the AST starts at the callee and ends one byte
after the closing parenthesis (go/ast/ast.go:512,554). -/
def argErrPos (calleeStart rightParen : Nat) : CallSpan :=
  ⟨calleeStart, rightParen, rightParen + 1⟩

theorem argErrPos_spec (calleeStart rightParen : Nat) :
    argErrPos calleeStart rightParen = ⟨calleeStart, rightParen, rightParen + 1⟩ := rfl

theorem argErrPos_highlight (calleeStart rightParen : Nat) (ordered : calleeStart ≤ rightParen) :
    let span := argErrPos calleeStart rightParen
    span.start ≤ span.highlight ∧ span.highlight + 1 = span.finish := by
  exact ⟨ordered, rfl⟩

end GoLean.Go.Types.ArgErrPos
