import GoLean.Math.RandV2.Zipf
import GoDiff.Math.Bits.Tuple

open GoLean.Math.RandV2

private def fields (z : ZipfState) : List Nat :=
  [z.imax, z.v, z.q, z.s, z.oneminusQ, z.oneminusQinv, z.hxm, z.hx0minusHxm]

def main : IO Unit := runTuple fun row => do
  let profile :: s :: v :: imax :: hInput :: invInput :: tail := row |
    throw (IO.userError "expected profile, Zipf inputs and callback words")
  let arm64 := profile == 2
  let fused := profile == 1
  let z := newZipf arm64 fused s.toNat v.toNat imax.toNat
  let constants := match z with
    | none => "nil"
    | some state =>
      String.intercalate "," ((fields state ++ [zipfH arm64 fused state hInput.toNat,
        zipfHinv arm64 fused state invInput.toNat]).map toString)
  let (status, value, draws) := zipfUint64 arm64 fused z (tail.map Int.toNat)
  return s!"{constants}|{status}:{value}:{draws}"
