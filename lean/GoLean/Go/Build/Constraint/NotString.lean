import Init.Data.BitVec.Basic

namespace GoLean.Go.Build.Constraint

/-- Go 1.27.0 go/build/constraint/expr.go:68–75.
The child renderer supplies its bytes and whether its dynamic type is binary. -/
def notString (child : Option (List (BitVec 8) × Bool)) :
    Except Unit (List (BitVec 8)) :=
  match child with
  | none => .error ()
  | some (bytes, binary) => .ok (33 :: if binary then 40 :: bytes ++ [41] else bytes)

theorem notString_binary (bytes : List (BitVec 8)) :
    notString (some (bytes, true)) = .ok (33 :: 40 :: bytes ++ [41]) := rfl

theorem notString_unary (bytes : List (BitVec 8)) :
    notString (some (bytes, false)) = .ok (33 :: bytes) := rfl

end GoLean.Go.Build.Constraint
