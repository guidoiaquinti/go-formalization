import GoDiff.Math.Bits.Tuple
import GoLean.Math.Cmplx.SignAndNaN

def main : IO Unit := runTuple fun row => do
  if row == [0] then
    let x := GoLean.Math.Cmplx.nan
    return s!"{x.1.toNat} {x.2.toNat} {GoLean.Math.Cmplx.isNaN x} {GoLean.Math.Cmplx.isInf x}"
  if row == [1] then
    let x := GoLean.Math.Cmplx.inf
    return s!"{x.1.toNat} {x.2.toNat} {GoLean.Math.Cmplx.isNaN x} {GoLean.Math.Cmplx.isInf x}"
  let [re, im] := row | throw (IO.userError "expected two complex128 component words")
  let x := (BitVec.ofNat 64 re.toNat, BitVec.ofNat 64 im.toNat)
  let result := GoLean.Math.Cmplx.conj x
  return s!"{result.1.toNat} {result.2.toNat} {GoLean.Math.Cmplx.isNaN x} {GoLean.Math.Cmplx.isInf x}"
