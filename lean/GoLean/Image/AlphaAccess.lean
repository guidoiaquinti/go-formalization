import GoLean.Image.RGBAAccess

namespace GoLean.Image

/-- Go 1.27.0 image/image.go:725–731. One byte per pixel and zero initialization. -/
def newAlpha (width : Nat) (r : Rectangle) : Option RGBAAllocation := do
  let length ← pixelBufferLength width 1 r
  return ⟨⟨r, rectangleDx width r⟩, length, 0⟩

/-- Go 1.27.0 image/image.go:636. -/
def alphaColorModel (_ : RGBAHeader) : String := "Alpha"

/-- Go 1.27.0 image/image.go:638. -/
def alphaBounds (h : RGBAHeader) : Rectangle := h.bounds

/-- Go 1.27.0 image/image.go:660–662. -/
def alphaPixOffset (width : Nat) (h : RGBAHeader) (p : Point) : Int :=
  let displacement := pointSub width p h.bounds.lower
  let row := pointMul width (pt displacement.y 0) h.stride
  (pointAdd width row (pt displacement.x 0)).x

/-- Go 1.27.0 image/image.go:650–656. The list models slice length. -/
def alphaAlphaAt (width : Nat) (h : RGBAHeader) (bytes : List Nat) (p : Point) : Option Nat :=
  if p.x < h.bounds.lower.x ∨ p.x ≥ h.bounds.upper.x ∨
      p.y < h.bounds.lower.y ∨ p.y ≥ h.bounds.upper.y then some 0
  else
    let i := alphaPixOffset width h p
    if i < 0 then none else bytes[i.toNat]?

/-- Go 1.27.0 image/image.go:644–648. Repeats the alpha byte in every channel. -/
def alphaRGBA64At (width : Nat) (h : RGBAHeader) (bytes : List Nat) (p : Point) :
    Option RGBAChannels := do
  let a ← alphaAlphaAt width h bytes p
  let wide := 257 * a
  return ⟨wide, wide, wide, wide⟩

/-- Go 1.27.0 image/image.go:640–642. The interface wraps an Alpha value. -/
def alphaAt (width : Nat) (h : RGBAHeader) (bytes : List Nat) (p : Point) :
    Option (String × Nat) :=
  (alphaAlphaAt width h bytes p).map fun a => ("Alpha", a)

theorem newAlpha_checked_length (width : Nat) (r : Rectangle)
    (failed : pixelBufferLength width 1 r = none) : newAlpha width r = none := by
  simp [newAlpha, failed]

theorem alphaBounds_preserves (h : RGBAHeader) : alphaBounds h = h.bounds := rfl
theorem alphaColorModel_tag (h : RGBAHeader) : alphaColorModel h = "Alpha" := rfl

theorem alphaPixOffset_axes (width : Nat) (h : RGBAHeader) (p : Point) :
    alphaPixOffset width h p =
      (pointAdd width
        (pointMul width (pt (pointSub width p h.bounds.lower).y 0) h.stride)
        (pt (pointSub width p h.bounds.lower).x 0)).x := rfl

theorem alphaAlphaAt_left (width : Nat) (h : RGBAHeader) (bytes : List Nat) (p : Point)
    (left : p.x < h.bounds.lower.x) :
    alphaAlphaAt width h bytes p = some 0 := by simp [alphaAlphaAt, left]

theorem alphaRGBA64At_expands (width : Nat) (h : RGBAHeader) (bytes : List Nat) (p : Point)
    (a : Nat) (source : alphaAlphaAt width h bytes p = some a) :
    alphaRGBA64At width h bytes p = some ⟨257 * a, 257 * a, 257 * a, 257 * a⟩ := by
  simp [alphaRGBA64At, source]

theorem alphaAt_wraps (width : Nat) (h : RGBAHeader) (bytes : List Nat) (p : Point)
    (a : Nat) (source : alphaAlphaAt width h bytes p = some a) :
    alphaAt width h bytes p = some ("Alpha", a) := by
  simp [alphaAt, source]

end GoLean.Image
