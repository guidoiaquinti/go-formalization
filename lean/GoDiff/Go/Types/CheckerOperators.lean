import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.CheckerOperators

open GoLean.Go.Types.CheckerOperators

private def describe : OperatorResult → String
  | .ok kind value => s!"{kind}:{value}"
  | .error category offset => s!"{category}@{offset}"
  | .diagnosed kind value category offset => s!"{kind}:{value}:{category}@{offset}"

def main : IO Unit := runTuple fun row => do
  let result ← match row with
    | [0,op,n] => pure (checkerUnary op.toNat n)
    | [1,width,kind,left,count,right,rhs] =>
      pure (checkerShift width.toNat kind.toNat left count (right == 1) rhs.toNat)
    | [2,op,kind,a,b,switchCase,rhs] =>
      pure (checkerComparison op.toNat kind.toNat a b (switchCase == 1) rhs.toNat)
    | [3,width,kind,n,allowed] =>
      pure (checkerIsValidIndex width.toNat kind.toNat n (allowed == 1))
    | _ => throw (IO.userError "incomplete checker operator profile")
  return describe result
