import GoLean.Compress.Flate.BlockSize

namespace GoLean.Compress.Flate.TokenEstimate

/-- Go 1.27.0 compress/flate/token.go:189. The exponent is read separately
from the signed significand. ARM64 fuses the two polynomial stages. -/
def mFastLog2 (fused : Bool) (bits : UInt32) : Float32 :=
  let exponent := Int.ofNat ((bits >>> 23) &&& 255).toNat - 128
  let significand := Float32.ofBits ((bits &&& 0x807fffff) + 0x3f800000)
  let a := Float32.ofBits 0xbeb08ff9
  let b := Float32.ofBits 0x40019420
  let c := Float32.ofBits 0x3f2cc4c7
  let approximation :=
    if fused then Float32.fma (Float32.fma a significand b) significand (-c)
    else (a * significand + b) * significand - c
  Float32.ofInt exponent + approximation

private def Shannon (fused : Bool) (inverse : Float32)
    (cost : Float32) (frequency : BitVec 16) : Float32 :=
  if frequency == 0 then cost
  else
    let count := frequency.toNat.toUInt64.toFloat32
    let probability := count * inverse
    let unit := min (15 : Float32) (max (1 : Float32) (-(mFastLog2 fused probability.toBits)))
    if fused then Float32.fma unit count cost else cost + unit * count

/-- Go 1.27.0 compress/flate/token.go:203. Visits the histogram slots in
array order, excluding the end marker and the unused distance entries. -/
def estimatedBits (fused : Bool) (count : BitVec 16) (filled : Int)
    (literal lengths offsets : List (BitVec 16)) : Nat :=
  let total := Int.ofNat count.toNat + filled
  if total ≤ 0 then 0
  else
    let lit := literal.take 256
    let lens := (lengths.drop 1).take 29
    let distances := offsets.take 30
    let inverse := 1 / Float32.ofInt total
    let shannon := lens.foldl (Shannon fused inverse) (lit.foldl (Shannon fused inverse) 0 + 15)
    let matchCount := lens.foldl (fun n frequency => n + frequency.toNat) 0
    let distanceCost :=
      if matchCount == 0 then shannon
      else distances.foldl (Shannon fused (1 / matchCount.toUInt64.toFloat32)) shannon
    let raw := BlockSize.extraBitSize 64 ⟨List.replicate 257 0 ++ lens,
      if matchCount == 0 then [] else distances, []⟩
    distanceCost.toUInt64.toNat + raw.toNat

theorem mFastLog2_one : (mFastLog2 false 0x3f800000).toBits = 1000463872 := by decide

theorem estimatedBits_zeroTotal (fused : Bool) (count : BitVec 16)
    (literal lengths offsets : List (BitVec 16)) :
    estimatedBits fused count (-(Int.ofNat count.toNat)) literal lengths offsets = 0 := by
  have h : Int.ofNat count.toNat + -(Int.ofNat count.toNat) ≤ 0 := by omega
  rw [estimatedBits, ite_eq_left h]

end GoLean.Compress.Flate.TokenEstimate
