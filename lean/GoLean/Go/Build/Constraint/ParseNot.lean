import GoLean.Go.Build.Constraint.Atom

namespace GoLean.Go.Build.Constraint

/-- Go 1.27.0 go/build/constraint/expr.go:257–270.
A successful lexer result reports the lookahead offset and whether it is "!". -/
def parseNot (size : Nat) (previous : Nat)
    (first second : Except AtomFailure (Nat × Bool))
    (atom : Except AtomFailure String) : Except AtomFailure (Bool × String) :=
  if size + 1 > 1000 then .error ⟨previous, .other "build expression too large"⟩
  else do
    let (_, negate) ← first
    if negate then
      let (offset, doubled) ← second
      if doubled then throw ⟨offset, .other "double negation not allowed"⟩
    let text ← atom
    return (negate, text)

theorem parseNot_tooLarge (size previous : Nat) (h : size + 1 > 1000)
    (first second : Except AtomFailure (Nat × Bool)) (atom : Except AtomFailure String) :
    parseNot size previous first second atom =
      .error ⟨previous, .other "build expression too large"⟩ := by
  simp [parseNot, h]

theorem parseNot_double (previous firstOffset secondOffset : Nat)
    (atom : Except AtomFailure String) :
    parseNot 999 previous (.ok (firstOffset, true)) (.ok (secondOffset, true)) atom =
      .error ⟨secondOffset, .other "double negation not allowed"⟩ := rfl

end GoLean.Go.Build.Constraint
