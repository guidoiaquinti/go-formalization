import GoLean.Image.AlphaAccess

namespace GoLean.Image

/-- Go 1.27.0 image/image.go:933–939. One byte per pixel and zero initialization. -/
def newGray (width : Nat) (r : Rectangle) : Option RGBAAllocation :=
  newAlpha width r

/-- Go 1.27.0 image/image.go:855. -/
def grayColorModel (_ : RGBAHeader) : String := "Gray"

/-- Go 1.27.0 image/image.go:857. -/
def grayBounds (h : RGBAHeader) : Rectangle := h.bounds

/-- Go 1.27.0 image/image.go:879–881. -/
def grayPixOffset (width : Nat) (h : RGBAHeader) (p : Point) : Int :=
  alphaPixOffset width h p

/-- Go 1.27.0 image/image.go:869–875. The list models slice length. -/
def grayGrayAt (width : Nat) (h : RGBAHeader) (bytes : List Nat) (p : Point) : Option Nat :=
  alphaAlphaAt width h bytes p

/-- Go 1.27.0 image/image.go:863–867. Expands the gray byte into RGB and returns full alpha, including outside bounds. -/
def grayRGBA64At (width : Nat) (h : RGBAHeader) (bytes : List Nat) (p : Point) :
    Option RGBAChannels := do
  let a ← grayGrayAt width h bytes p
  let wide := 257 * a
  return ⟨wide, wide, wide, 65535⟩

/-- Go 1.27.0 image/image.go:859–861. The interface wraps a Gray value. -/
def grayAt (width : Nat) (h : RGBAHeader) (bytes : List Nat) (p : Point) :
    Option (String × Nat) :=
  (grayGrayAt width h bytes p).map fun a => ("Gray", a)

theorem newGray_checked_length (width : Nat) (r : Rectangle)
    (failed : pixelBufferLength width 1 r = none) : newGray width r = none :=
  newAlpha_checked_length width r failed

theorem grayBounds_preserves (h : RGBAHeader) : grayBounds h = h.bounds := rfl
theorem grayColorModel_tag (h : RGBAHeader) : grayColorModel h = "Gray" := rfl

theorem grayPixOffset_axes (width : Nat) (h : RGBAHeader) (p : Point) :
    grayPixOffset width h p =
      (pointAdd width
        (pointMul width (pt (pointSub width p h.bounds.lower).y 0) h.stride)
        (pt (pointSub width p h.bounds.lower).x 0)).x := rfl

theorem grayGrayAt_left (width : Nat) (h : RGBAHeader) (bytes : List Nat) (p : Point)
    (left : p.x < h.bounds.lower.x) :
    grayGrayAt width h bytes p = some 0 :=
  alphaAlphaAt_left width h bytes p left

theorem grayRGBA64At_expands (width : Nat) (h : RGBAHeader) (bytes : List Nat) (p : Point)
    (a : Nat) (source : grayGrayAt width h bytes p = some a) :
    grayRGBA64At width h bytes p = some ⟨257 * a, 257 * a, 257 * a, 65535⟩ := by
  simp [grayRGBA64At, source]

theorem grayAt_wraps (width : Nat) (h : RGBAHeader) (bytes : List Nat) (p : Point)
    (a : Nat) (source : grayGrayAt width h bytes p = some a) :
    grayAt width h bytes p = some ("Gray", a) := by
  simp [grayAt, source]

end GoLean.Image
