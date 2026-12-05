import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.CheckerNames

open GoLean.Go.Types.CheckerNames

def main : IO Unit := runTuple fun row => do
  match row with
  | [0, form, offset] => pure (checkerDeclare form.toNat offset.toNat)
  | [1, scope, kind, offset, wantType] =>
    pure (checkerIdent (scope == 1) kind.toNat offset.toNat (wantType == 1))
  | [2, first, second, offset] => pure (checkerUse first.toNat second.toNat offset.toNat)
  | _ => throw (IO.userError "incomplete checker name profile")
