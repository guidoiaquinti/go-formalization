import GoLean.Math.Big.FloatValidate
import GoDiff.Math.Bits.Tuple

open GoLean.Math.Big.FloatValidate

def main : IO Unit := runTuple fun row => do
  let [width,form,prec,words,mant,neg,exp] := row
    | throw (IO.userError "expected floating-point validation state")
  let message := validate0 width.toNat form.toNat prec.toNat words.toNat mant.toNat (neg != 0) exp
  let panic := match validate with
    | .error e => e
    | .ok _ => ""
  return message ++ "|" ++ panic
