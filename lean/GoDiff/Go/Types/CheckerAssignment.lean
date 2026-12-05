import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.CheckerAssignment

open GoLean.Go.Types.CheckerAssignment

def main : IO Unit := runTuple fun row => do
  match row with
  | [0, kind, n] => pure (checkerConvertUntyped kind.toNat n)
  | [1, kind, n] => pure (checkerAssignVar kind.toNat n)
  | [2, form, lhs, rhs] => pure (checkerAssignError (form == 0) lhs.toNat rhs.toNat 2)
  | _ => throw (IO.userError "incomplete checker assignment profile")
