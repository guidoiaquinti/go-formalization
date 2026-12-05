namespace GoLean.Go.Build.Constraint

/-- Go 1.27.0 go/build/constraint/expr.go:457–467.
Each input rune carries its Unicode letter-or-decimal-digit classification. -/
def validTagRune (entry : Nat × Bool) : Bool :=
  entry.2 || entry.1 == 95 || entry.1 == 46

def isValidTag (runes : List (Nat × Bool)) : Bool :=
  match runes with
  | [] => false
  | _ :: _ => runes.all validTagRune

theorem isValidTag_nonempty (first : Nat × Bool) (rest : List (Nat × Bool)) :
    isValidTag (first :: rest) = (validTagRune first && rest.all validTagRune) := rfl

theorem isValidTag_empty : isValidTag [] = false := rfl

end GoLean.Go.Build.Constraint
