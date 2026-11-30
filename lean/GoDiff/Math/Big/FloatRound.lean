import GoLean.Math.Big.FloatRound
import GoDiff.Math.Bits.Tuple

open GoLean.Math.Big.FloatRound

def main : IO Unit := runTuple fun row => do
  let [width,form,neg,prec,mode,exp,acc,mant,words,sticky,newExp] := row
    | throw (IO.userError "expected floating-point rounding state")
  let s : State := ⟨form.toNat, neg != 0, prec.toNat, mode.toNat, exp, acc, mant.toNat, words.toNat⟩
  let wire := fun (f : State) => s!"{f.form}:{f.exponent}:{f.accuracy}:{f.words}:{f.mantissa}"
  return wire (round width.toNat s (sticky != 0)) ++ "|" ++
    wire (setExpAndRound width.toNat s newExp (sticky != 0))
