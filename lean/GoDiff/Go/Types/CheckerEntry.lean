import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.CheckerEntry

open GoLean.Go.Types.CheckerEntry

def main : IO Unit := runTuple fun row => do
  match row with
  | [0, scope, kind, n] => pure (checkExpr scope.toNat kind.toNat n)
  | [1, mode, n] => pure (checkerFiles mode.toNat n)
  | _ => throw (IO.userError "incomplete checker entry profile")
