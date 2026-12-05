namespace GoLean.Image.Jpeg

structure Sampling where
  h0 : Nat
  h1 : Nat
  h2 : Nat
  v0 : Nat
  v1 : Nat
  v2 : Nat

structure RGBPlanes where
  width : Nat
  height : Nat
  originY : Nat
  verticalDivisor : Nat
  yStride : Nat
  cStride : Nat
  y : Array Nat
  cb : Array Nat
  cr : Array Nat

/-- Go 1.27.0 image/jpeg/reader.go:757–792. The plane arrays contain enough
storage for the supplied geometry and the sampling factors are positive.
Only the vertical divisor is needed for COffset at the start of each row. -/
def convertToRGB (s : Sampling) (p : RGBPlanes) : Option (List Nat) :=
  if s.h1 != s.h2 || s.h0 % s.h1 != 0 || s.v1 != s.v2 || s.v0 % s.v1 != 0 then none
  else
    let scale := s.h0 / s.h1
    some <| (List.range p.height).flatMap fun row =>
      let yOffset := row * p.yStride
      let cOffset := ((row + p.originY) / p.verticalDivisor - p.originY / p.verticalDivisor) * p.cStride
      (List.range p.width).flatMap fun col =>
        let c := cOffset + col / scale
        [p.y[yOffset + col]!, p.cb[c]!, p.cr[c]!, 255]

theorem convertToRGB_mismatchedChroma (s : Sampling) (p : RGBPlanes) (h : s.h1 ≠ s.h2) :
    convertToRGB s p = none := by simp [convertToRGB, h]

end GoLean.Image.Jpeg
