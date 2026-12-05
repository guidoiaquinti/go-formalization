namespace GoLean.Go.Build.Constraint

inductive AtomError where
  | unexpectedEnd
  | missingClose
  | other (message : String)

structure AtomFailure where
  offset : Nat
  kind : AtomError

inductive AtomToken where
  | openParen
  | tag (text : String)
  | endOfInput
  | unexpected (text : String)

/-- Go 1.27.0 go/build/constraint/expr.go:276–304.
Nested parsing supplies the expression and whether the lookahead is a close
parenthesis. The lexer supplies the outcome of the final advance. -/
def parseAtom (offset : Nat) (token : AtomToken)
    (nested : Except AtomFailure (String × Bool))
    (advance : Except AtomFailure Unit) : Except AtomFailure String :=
  match token with
  | .openParen =>
    match nested with
    | .error ⟨atOffset, .unexpectedEnd⟩ => .error ⟨atOffset, .missingClose⟩
    | .error err => .error err
    | .ok (expr, true) => advance.map (fun _ => expr)
    | .ok (_, false) => .error ⟨offset, .missingClose⟩
  | .tag text => advance.map (fun _ => text)
  | .endOfInput => .error ⟨offset, .unexpectedEnd⟩
  | .unexpected token => .error ⟨offset, .other ("unexpected token " ++ token)⟩

theorem parseAtom_relabelsEnd (openOffset endOffset : Nat) (advance : Except AtomFailure Unit) :
    parseAtom openOffset .openParen (.error ⟨endOffset, .unexpectedEnd⟩) advance =
      .error ⟨endOffset, .missingClose⟩ := rfl

theorem parseAtom_missingClose (offset : Nat) (expr : String) (advance : Except AtomFailure Unit) :
    parseAtom offset .openParen (.ok (expr, false)) advance =
      .error ⟨offset, .missingClose⟩ := rfl

end GoLean.Go.Build.Constraint
