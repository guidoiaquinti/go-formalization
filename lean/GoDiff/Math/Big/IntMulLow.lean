import GoLean.Math.Big.IntMulLow
import GoDiff.Math.Bits.Tuple

open GoLean.Math.Big (NatStorage IntWords)
open GoLean.Math.Big.NatMul (pack words)
open GoLean.Math.Big.IntMulLow

def main : IO Unit := runTuple fun row => do
  let [width, z, cap, nilFlag, x, m, y, n, tag] := row
    | throw (IO.userError "expected signed product and projection fixture")
  let w := width.toNat
  let dst : NatStorage w := ⟨words w cap.toNat z.toNat, cap.toNat / 2, nilFlag != 0⟩
  let a : IntWords w := ⟨x < 0, words w m.toNat x.natAbs⟩
  let b : IntWords w := ⟨y < 0, words w n.toNat y.natAbs⟩
  let (negative, r) := multiply dst a b (tag ≥ 3) (tag == 1 || tag == 2 || tag == 4)
  let old := if r.reused then r.slice.backing else dst.backing
  let s := r.slice
  let altWords := if x == 0 then [] else words 32 ((x.natAbs.log2 + 32)/32) x.natAbs
  return s!"{negative}:{s.length}:{s.backing.length}:{s.nilSlice}:{r.reused}:{pack s.backing}:{pack old}|{(low32 a.words).toNat}:{low64 a.words}|{(low32 altWords).toNat}:{low64 altWords}"
