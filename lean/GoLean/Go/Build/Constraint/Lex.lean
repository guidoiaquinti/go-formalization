import GoLean.Go.Build.Constraint.IsValidTag

namespace GoLean.Go.Build.Constraint

structure LexRune where
  code : Nat
  width : Nat
  letterOrDigit : Bool

inductive LexResult where
  | token (start length : Nat) (isTag : Bool)
  | invalid (offset code : Nat)

private def skipLexSpace (offset : Nat) : List LexRune → Nat × List LexRune
  | [] => (offset, [])
  | rune :: rest =>
    if rune.code == 32 || rune.code == 9 then skipLexSpace (offset + rune.width) rest
    else (offset, rune :: rest)

private def tagWidth : List LexRune → Nat
  | [] => 0
  | rune :: rest =>
    if validTagRune (rune.code, rune.letterOrDigit) then rune.width + tagWidth rest else 0

/-- Go 1.27.0 go/build/constraint/expr.go:313–354.
The input suffix carries decoded runes, byte widths and Unicode classifications. -/
def lexExpr (offset : Nat) (input : List LexRune) : LexResult :=
  let (start, remaining) := skipLexSpace offset input
  match remaining with
  | [] => .token start 0 false
  | first :: rest =>
    if first.code == 40 || first.code == 41 || first.code == 33 then
      .token start 1 false
    else if first.code == 38 || first.code == 124 then
      match rest with
      | second :: _ =>
        if first.code == second.code then .token start 2 false else .invalid start first.code
      | [] => .invalid start first.code
    else
      let length := tagWidth remaining
      if length == 0 then .invalid start first.code else .token start length true

theorem lexExpr_end (offset : Nat) :
    lexExpr offset [] = .token offset 0 false := rfl

theorem lexExpr_loneAmpersand (offset : Nat) :
    lexExpr offset [⟨38, 1, false⟩] = .invalid offset 38 := rfl

theorem lexExpr_doublePipe (offset : Nat) (rest : List LexRune) :
    lexExpr offset (⟨124, 1, false⟩ :: ⟨124, 1, false⟩ :: rest) =
      .token offset 2 false := rfl

end GoLean.Go.Build.Constraint
