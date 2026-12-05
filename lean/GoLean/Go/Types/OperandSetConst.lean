import GoLean.Go.Types.CheckerLiterals

namespace GoLean.Go.Types.OperandSetConst

open GoLean.Go.Constant (LiteralValue)

structure Operand where
  mode : Nat
  kind : Nat
  val : Option LiteralValue

private def literalKind : Nat → Option Nat
  | 0 => some 20
  | 1 => some 22
  | 2 => some 23
  | 3 => some 21
  | 4 => some 24
  | _ => none

/-- Go 1.27.0, go/types/operand.go:285–311. The parsed result is separate
from the chosen untyped kind. Failed parsing preserves the previous value. -/
def applyLiteral (x : Operand) (token : Nat) (parsed : LiteralValue) : Except Unit Operand :=
  match literalKind token with
  | none => .error ()
  | some kind =>
    match parsed with
    | .unknown => .ok { x with mode := 0, kind := 0 }
    | val => .ok ⟨4, kind, some val⟩

def setConst (x : Operand) (token : Nat) (bytes : List Nat) : Except Unit Operand :=
  applyLiteral x token (GoLean.Go.Types.CheckerLiterals.checkerBasicLit token bytes)

theorem unsupportedToken (x : Operand) (token : Nat) (bytes : List Nat) (unsupported : 5 ≤ token) :
    setConst x token bytes = .error () := by
  rcases token with _ | _ | _ | _ | _ | _ <;> try omega
  rfl

theorem unknownKeepsValue (x : Operand) (token : Nat) (bytes : List Nat)
    (supported : token < 5)
    (unknown : GoLean.Go.Types.CheckerLiterals.checkerBasicLit token bytes = .unknown) :
    setConst x token bytes = .ok ⟨0, 0, x.val⟩ := by
  rw [setConst, unknown]
  rcases token with _ | _ | _ | _ | _ | _
  all_goals first | rfl | omega

theorem constantFields (x : Operand) (token : Fin 5) (bytes : List Nat)
    (known : GoLean.Go.Types.CheckerLiterals.checkerBasicLit token.val bytes ≠ .unknown) :
    setConst x token.val bytes = .ok ⟨4, ([20,22,23,21,24][token.val]?).getD 0,
      some (GoLean.Go.Types.CheckerLiterals.checkerBasicLit token.val bytes)⟩ := by
  unfold setConst
  generalize GoLean.Go.Types.CheckerLiterals.checkerBasicLit token.val bytes = value at known ⊢
  have within := token.isLt
  have cases : token.val = 0 ∨ token.val = 1 ∨ token.val = 2 ∨ token.val = 3 ∨ token.val = 4 := by omega
  rcases cases with h | h | h | h | h <;> rw [h] <;> cases value <;> first | rfl | exact (known rfl).elim

end GoLean.Go.Types.OperandSetConst
