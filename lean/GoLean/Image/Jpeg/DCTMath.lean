import Init.Data.BitVec.Lemmas

namespace GoLean.Image.Jpeg

/-- Go 1.27.0 image/jpeg/dct.go:76–82. Narrow arithmetic wraps at 32 bits. -/
def dctBox (x0 x1 cosine sine : BitVec 32) : BitVec 32 × BitVec 32 :=
  let sum := cosine * (x0 + x1)
  (sum + (sine - cosine) * x1, sum - (cosine + sine) * x0)

/-- Go 1.27.0 image/jpeg/dct.go:147–149. A negative shift panics.
The shift counts here are expressed as mathematical differences. -/
def c (x : BitVec 64) (bits : Int) : Option (BitVec 32) :=
  if bits > 59 then none
  else
    let rounding := (1 : BitVec 64) <<< (59 - bits).toNat
    let shifted := (x + rounding) >>> (60 - bits).toNat
    some (BitVec.ofNat 32 shifted.toNat)

theorem dctBox_zero (cosine sine : BitVec 32) :
    dctBox 0 0 cosine sine = (0, 0) := by simp [dctBox]

theorem c_badShift (x : BitVec 64) (bits : Int) (h : bits > 59) :
    c x bits = none := by simp [c, h]

end GoLean.Image.Jpeg
