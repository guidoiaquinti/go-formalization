import GoLean.Math.Big.IntRatGobDecode
import GoDiff.Math.Bits.Tuple

open GoLean.Math.Big.IntRatGobDecode

private def emit (i : Integer) : String :=
  s!"{i.negative}:{i.magnitude}"

def main : IO Unit := runTuple fun row => do
  let width :: seed :: raw := row
    | throw (IO.userError "expected native width, receiver state and bytes")
  let integer : Option Integer :=
    if seed == 2 then none else some (if seed == 1 then ⟨true,37⟩ else {})
  let rational : Option Rational :=
    integer.map (fun i => ⟨i, if seed == 1 then ⟨true,19⟩ else {}⟩)
  let bytes := raw.map Int.toNat
  let (i, ierr) := intGobDecode integer bytes
  let (r, rerr) := ratGobDecode width.toNat rational bytes
  let rat := r.map (fun x => s!"{emit x.numerator}/{emit x.denominator}")
  return s!"{(i.map emit).getD "-"}|{ierr};{rat.getD "-"}|{rerr}"
