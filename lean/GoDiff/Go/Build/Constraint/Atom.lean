import GoDiff.Math.Bits.Tuple
import GoLean.Go.Build.Constraint.Atom

open GoLean.Go.Build.Constraint

def main : IO Unit := runTuple fun row => do
  let mode :: offset :: len :: _ := row | throw (IO.userError "expected atom profile")
  let pos := offset.toNat
  let tag := String.ofList (List.replicate len.toNat 'a')
  let token : AtomToken :=
    if mode < 4 then .openParen
    else if mode < 6 then .tag tag
    else if mode == 6 then .endOfInput else .unexpected ")"
  let nested : Except AtomFailure (String × Bool) :=
    if mode == 2 then .error ⟨pos + 1, .unexpectedEnd⟩
    else if mode == 3 then .error ⟨pos + 1, .other "unexpected token )"⟩
    else .ok (tag, mode == 0)
  let advance : Except AtomFailure Unit :=
    if mode == 5 then .error ⟨pos + len.toNat, .other "invalid syntax at &"⟩ else .ok ()
  match parseAtom pos token nested advance with
  | .ok expr => return "ok " ++ expr
  | .error err =>
    let message := match err.kind with
      | .unexpectedEnd => "unexpected end of expression"
      | .missingClose => "missing close paren"
      | .other message => message
    return s!"error {err.offset} {message}"
