import GoDiff.Math.Bits.Tuple
import GoLean.Go.Build.Constraint.ParseNot

open GoLean.Go.Build.Constraint

def main : IO Unit := runTuple fun row => do
  let [mode, size, offset, length] := row | throw (IO.userError "expected not-parser profile")
  let pos := offset.toNat
  let tag := String.ofList (List.replicate length.toNat 'a')
  let first : Except AtomFailure (Nat × Bool) :=
    if mode == 3 then .error ⟨pos, .other "invalid syntax at &"⟩
    else .ok (pos, mode == 1 || mode == 2 || mode == 4 || mode == 5)
  let second : Except AtomFailure (Nat × Bool) :=
    if mode == 4 then .error ⟨pos + 1, .other "invalid syntax at &"⟩
    else .ok (pos + 1, mode == 2)
  let atom : Except AtomFailure String :=
    if mode == 5 then .error ⟨pos + 1, .unexpectedEnd⟩
    else if mode == 6 then .error ⟨pos, .other "unexpected token )"⟩ else .ok tag
  match parseNot size.toNat 17 first second atom with
  | .ok (negated, expr) => return "ok " ++ (if negated then "!" else "") ++ expr
  | .error err =>
    let message := match err.kind with
      | .unexpectedEnd => "unexpected end of expression"
      | .missingClose => "missing close paren"
      | .other message => message
    return s!"error {err.offset} {message}"
