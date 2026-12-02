import Init.Data.BitVec.Basic

namespace GoLean.Crypto.Des

private def placeBits (src : BitVec 64) (remaining : Nat) (block : BitVec 64) :
    List (BitVec 8) → BitVec 64
  | [] => block
  | index :: rest =>
    let position := remaining - 1
    let bit := (src >>> index.toNat) &&& 1
    placeBits src position (block ||| (bit <<< position)) rest

/-- Go 1.27.0 crypto/des/block.go:77–83. Each index selects a source
bit from the low end and places it in reverse table order. -/
def permuteBlock (src : BitVec 64) (permutation : List (BitVec 8)) : BitVec 64 :=
  placeBits src permutation.length 0 permutation

theorem permuteBlock_empty (src : BitVec 64) : permuteBlock src [] = 0 := rfl

theorem permuteBlock_repeated_and_out_of_range :
    permuteBlock 1 [0, 64, 0] = 5 := by decide

private def swapOuterPairs (block : BitVec 64) : BitVec 64 :=
  let high := block >>> 48
  let low := block <<< 48
  block ^^^ high ^^^ low ^^^ (high <<< 48) ^^^ (low >>> 48)

private def swapBytePairs (block : BitVec 64) : BitVec 64 :=
  let a := (block >>> 32) &&& 0xff00ff
  let b := block &&& 0xff00ff00
  block ^^^ (a <<< 32) ^^^ b ^^^ (a <<< 8) ^^^ (b <<< 24)

private def swapNibbles (block : BitVec 64) : BitVec 64 :=
  let a := block &&& 0x0f0f00000f0f0000
  let b := block &&& 0x0000f0f00000f0f0
  block ^^^ a ^^^ b ^^^ (a >>> 12) ^^^ (b <<< 12)

private def swapBitPairs (block : BitVec 64) : BitVec 64 :=
  let a := block &&& 0x3300330033003300
  let b := block &&& 0x00cc00cc00cc00cc
  block ^^^ a ^^^ b ^^^ (a >>> 6) ^^^ (b <<< 6)

private def swapAlternatingBits (block : BitVec 64) : BitVec 64 :=
  let a := block &&& 0xaaaaaaaa55555555
  block ^^^ a ^^^ (a >>> 33) ^^^ (a <<< 33)

/-- Go 1.27.0 crypto/des/block.go:109–173. Five masked XOR steps
implement the fixed DES initial permutation. -/
def permuteInitialBlock (input : BitVec 64) : BitVec 64 :=
  swapAlternatingBits (swapBitPairs (swapNibbles (swapBytePairs (swapOuterPairs input))))

/-- Go 1.27.0 crypto/des/block.go:177–199 runs the initial permutation's
five bit exchanges in reverse order. -/
def permuteFinalBlock (input : BitVec 64) : BitVec 64 :=
  swapOuterPairs (swapBytePairs (swapNibbles (swapBitPairs (swapAlternatingBits input))))

theorem permuteFinalBlock_referenceWord :
    permuteFinalBlock 0xcc00ccfff0aaf0aa = 0x0123456789abcdef := by decide

theorem permuteInitialBlock_referenceWord :
    permuteInitialBlock 0x0123456789abcdef = 0xcc00ccfff0aaf0aa := by decide

end GoLean.Crypto.Des
