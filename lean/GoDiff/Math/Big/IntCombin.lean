import GoLean.Math.Big.IntCombin
import GoDiff.Math.Bits.Tuple

open GoLean.Math.Big.IntCombin

def main : IO Unit := runTuple fun row => do
  let [a,b,u,v,n,k,radicand] := row | throw (IO.userError "expected integer arithmetic inputs")
  let root := match intSqrt radicand with
    | .error message => message
    | .ok result => toString result
  let naturalRoot := if radicand < 0 then "-" else toString (natSqrt radicand.toNat)
  return s!"{intMulRange a b}|{natMulRange u.toNat v.toNat}|{intBinomial n k}|{root}|{naturalRoot}"
