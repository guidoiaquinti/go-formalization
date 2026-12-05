import GoLean.Image.Rectangle

namespace GoLean.Image

private def maximum (width : Nat) : Int := 2 ^ (width - 1) - 1

/-- Go 1.27.0 image/geom.go:308–319. -/
def add2NonNeg (width : Nat) (x y : Int) : Int :=
  if x < 0 ∨ y < 0 ∨ x + y > maximum width then -1 else x + y

/-- Go 1.27.0 image/geom.go:287–305. Both Mul64 stages reject nonzero
high words before checking whether the low word fits in int. -/
def mul3NonNeg (width : Nat) (x y z : Int) : Int :=
  let xy := x * y
  let xyz := xy * z
  if x < 0 ∨ y < 0 ∨ z < 0 then -1
  else if xy ≥ 2^64 then -1
  else if xyz ≥ 2^64 ∨ xyz > maximum width then -1
  else xyz

/-- Go 1.27.0 image/image.go:95–102. None denotes the allocation-size panic. -/
def pixelBufferLength (width : Nat) (bytesPerPixel : Int) (r : Rectangle) : Option Int :=
  let size := mul3NonNeg width bytesPerPixel (rectangleDx width r) (rectangleDy width r)
  if size < 0 then none else some size

theorem add2NonNeg_negative (width : Nat) (x y : Int) (negative : x < 0) :
    add2NonNeg width x y = -1 := by simp [add2NonNeg, negative]

theorem mul3NonNeg_intermediate (width : Nat) (x y z : Int) (huge : 2^64 ≤ x * y) :
    mul3NonNeg width x y z = -1 := by
  by_cases negative : x < 0 ∨ y < 0 ∨ z < 0 <;> simp only [mul3NonNeg, negative, ite_true, ite_false, huge]

theorem pixelBufferLength_negative (width : Nat) (bytesPerPixel : Int) (r : Rectangle)
    (negative : bytesPerPixel < 0) : pixelBufferLength width bytesPerPixel r = none := by
  simp [pixelBufferLength, mul3NonNeg, negative]

end GoLean.Image
