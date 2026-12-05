import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.CheckerCalls

open GoLean.Go.Types.CheckerCalls

def main : IO Unit := runTuple fun row => do
  match row with
  | [0, form] => pure (checkerCallExpr form.toNat)
  | [1, form] => pure (checkerArguments form.toNat)
  | [2, form, n] => pure (checkerExprList form.toNat n)
  | _ => throw (IO.userError "incomplete checker call profile")
