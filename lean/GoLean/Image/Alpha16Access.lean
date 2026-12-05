import GoLean.Image.RGBAAccess

namespace GoLean.Image

/-- Go 1.27.0 image/image.go:836–842. Two bytes per pixel and zero initialization. -/
def newAlpha16 (width : Nat) (r : Rectangle) : Option RGBAAllocation := do
  let length ← pixelBufferLength width 2 r
  let stride := (pointMul width (pt (rectangleDx width r) 0) 2).x
  return ⟨⟨r, stride⟩, length, 0⟩

/-- Go 1.27.0 image/image.go:744. -/
def alpha16ColorModel (_ : RGBAHeader) : String := "Alpha16"

/-- Go 1.27.0 image/image.go:746. -/
def alpha16Bounds (h : RGBAHeader) : Rectangle := h.bounds

/-- Go 1.27.0 image/image.go:767–769. -/
def alpha16PixOffset (width : Nat) (h : RGBAHeader) (p : Point) : Int :=
  let displacement := pointSub width p h.bounds.lower
  let row := pointMul width (pt displacement.y 0) h.stride
  (pointAdd width row (pointMul width (pt displacement.x 0) 2)).x

/-- Go 1.27.0 image/image.go:757–763. Reads a big-endian alpha pair. The list models slice length. -/
def alpha16Alpha16At (width : Nat) (h : RGBAHeader) (bytes : List Nat) (p : Point) : Option Nat :=
  if p.x < h.bounds.lower.x ∨ p.x ≥ h.bounds.upper.x ∨
      p.y < h.bounds.lower.y ∨ p.y ≥ h.bounds.upper.y then some 0
  else
    let i := alpha16PixOffset width h p
    let j := (pointAdd width (pt i 0) (pt 1 0)).x
    if i < 0 ∨ j < 0 then none else do
      let high ← bytes[i.toNat]?
      let low ← bytes[j.toNat]?
      return high * 256 + low

/-- Go 1.27.0 image/image.go:752–755. Copies the 16-bit alpha value into every channel. -/
def alpha16RGBA64At (width : Nat) (h : RGBAHeader) (bytes : List Nat) (p : Point) :
    Option RGBAChannels := do
  let a ← alpha16Alpha16At width h bytes p
  return ⟨a, a, a, a⟩

/-- Go 1.27.0 image/image.go:748–750. The interface wraps an Alpha16 value. -/
def alpha16At (width : Nat) (h : RGBAHeader) (bytes : List Nat) (p : Point) :
    Option (String × Nat) :=
  (alpha16Alpha16At width h bytes p).map fun a => ("Alpha16", a)

theorem newAlpha16_checked_length (width : Nat) (r : Rectangle)
    (failed : pixelBufferLength width 2 r = none) : newAlpha16 width r = none := by
  simp [newAlpha16, failed]

theorem alpha16Bounds_preserves (h : RGBAHeader) : alpha16Bounds h = h.bounds := rfl
theorem alpha16ColorModel_tag (h : RGBAHeader) : alpha16ColorModel h = "Alpha16" := rfl

theorem alpha16PixOffset_axes (width : Nat) (h : RGBAHeader) (p : Point) :
    alpha16PixOffset width h p =
      (pointAdd width
        (pointMul width (pt (pointSub width p h.bounds.lower).y 0) h.stride)
        (pointMul width (pt (pointSub width p h.bounds.lower).x 0) 2)).x := rfl

theorem alpha16Alpha16At_left (width : Nat) (h : RGBAHeader) (bytes : List Nat) (p : Point)
    (left : p.x < h.bounds.lower.x) :
    alpha16Alpha16At width h bytes p = some 0 := by simp [alpha16Alpha16At, left]

theorem alpha16RGBA64At_repeats (width : Nat) (h : RGBAHeader) (bytes : List Nat) (p : Point)
    (a : Nat) (source : alpha16Alpha16At width h bytes p = some a) :
    alpha16RGBA64At width h bytes p = some ⟨a, a, a, a⟩ := by
  simp [alpha16RGBA64At, source]

theorem alpha16At_wraps (width : Nat) (h : RGBAHeader) (bytes : List Nat) (p : Point)
    (a : Nat) (source : alpha16Alpha16At width h bytes p = some a) :
    alpha16At width h bytes p = some ("Alpha16", a) := by
  simp [alpha16At, source]

end GoLean.Image
