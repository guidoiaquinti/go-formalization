import GoLean.Image.Color.YCbCrToRGB

namespace GoLean.Image.Jpeg

structure ColorPlane where
  samples : Array Nat
  stride : Nat
  subsampled : Bool

private def sample (plane : ColorPlane) (x y : Nat) : Nat :=
  plane.samples[y * plane.stride + x]!

structure BlackInput where
  adobeValid : Bool
  transform : Nat
  width : Nat
  height : Nat
  originX : Nat
  originY : Nat
  hDivisor : Nat
  vDivisor : Nat
  y : ColorPlane
  cb : ColorPlane
  cr : ColorPlane
  black : ColorPlane

private def adobeSample (plane : ColorPlane) (x y : Nat) : Nat :=
  let div := if plane.subsampled then 2 else 1
  255 - sample plane (x / div) (y / div)

/-- Go 1.27.0 image/jpeg/reader.go:680–743. Planes hold enough bytes for
the chosen layout. Nonzero transforms use the existing YCbCr color model. -/
def applyBlack (p : BlackInput) : Option (List Nat) :=
  if !p.adobeValid then none
  else some <| (List.range p.height).flatMap fun y =>
    (List.range p.width).flatMap fun x =>
      if p.transform == 0 then
        [adobeSample p.y x y, adobeSample p.cb x y, adobeSample p.cr x y, adobeSample p.black x y]
      else if p.hDivisor == 4 then
        -- DrawYCbCr declines 4:1:1 and 4:1:0, leaving the fresh RGB bytes zero.
        [0, 0, 0, 255 - sample p.black x y]
      else
        let cx := (x + p.originX) / p.hDivisor - p.originX / p.hDivisor
        let cy := (y + p.originY) / p.vDivisor - p.originY / p.vDivisor
        let (r,g,b) := GoLean.Image.Color.yCbCrToRGB
          (BitVec.ofNat 8 (sample p.y x y))
          (BitVec.ofNat 8 (sample p.cb cx cy))
          (BitVec.ofNat 8 (sample p.cr cx cy))
        [r.toNat, g.toNat, b.toNat, 255 - sample p.black x y]

theorem applyBlack_missingAdobe (p : BlackInput) (h : p.adobeValid = false) :
    applyBlack p = none := by simp [applyBlack, h]

end GoLean.Image.Jpeg
