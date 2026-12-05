import GoLean.Image.Alpha16Access

namespace GoLean.Image

/-- Go 1.27.0 image/image.go:1033–1039. Two bytes per pixel and zero initialization. -/
def newGray16 (width : Nat) (r : Rectangle) : Option RGBAAllocation :=
  newAlpha16 width r

/-- Go 1.27.0 image/image.go:952. -/
def gray16ColorModel (_ : RGBAHeader) : String := "Gray16"

/-- Go 1.27.0 image/image.go:954. -/
def gray16Bounds (h : RGBAHeader) : Rectangle := h.bounds

/-- Go 1.27.0 image/image.go:975–977. -/
def gray16PixOffset (width : Nat) (h : RGBAHeader) (p : Point) : Int :=
  alpha16PixOffset width h p

/-- Go 1.27.0 image/image.go:965–971. The list models slice length. -/
def gray16Gray16At (width : Nat) (h : RGBAHeader) (bytes : List Nat) (p : Point) : Option Nat :=
  alpha16Alpha16At width h bytes p

/-- Go 1.27.0 image/image.go:960–963. Copies the gray word into RGB and returns full alpha, including outside bounds. -/
def gray16RGBA64At (width : Nat) (h : RGBAHeader) (bytes : List Nat) (p : Point) :
    Option RGBAChannels := do
  let a ← gray16Gray16At width h bytes p
  return ⟨a, a, a, 65535⟩

/-- Go 1.27.0 image/image.go:956–958. The interface wraps a Gray16 value. -/
def gray16At (width : Nat) (h : RGBAHeader) (bytes : List Nat) (p : Point) :
    Option (String × Nat) :=
  (gray16Gray16At width h bytes p).map fun a => ("Gray16", a)

theorem newGray16_checked_length (width : Nat) (r : Rectangle)
    (failed : pixelBufferLength width 2 r = none) : newGray16 width r = none :=
  newAlpha16_checked_length width r failed

theorem gray16Bounds_preserves (h : RGBAHeader) : gray16Bounds h = h.bounds := rfl
theorem gray16ColorModel_tag (h : RGBAHeader) : gray16ColorModel h = "Gray16" := rfl

theorem gray16PixOffset_axes (width : Nat) (h : RGBAHeader) (p : Point) :
    gray16PixOffset width h p =
      (pointAdd width
        (pointMul width (pt (pointSub width p h.bounds.lower).y 0) h.stride)
        (pointMul width (pt (pointSub width p h.bounds.lower).x 0) 2)).x := rfl

theorem gray16Gray16At_left (width : Nat) (h : RGBAHeader) (bytes : List Nat) (p : Point)
    (left : p.x < h.bounds.lower.x) :
    gray16Gray16At width h bytes p = some 0 :=
  alpha16Alpha16At_left width h bytes p left

theorem gray16RGBA64At_repeats (width : Nat) (h : RGBAHeader) (bytes : List Nat) (p : Point)
    (a : Nat) (source : gray16Gray16At width h bytes p = some a) :
    gray16RGBA64At width h bytes p = some ⟨a, a, a, 65535⟩ := by
  simp [gray16RGBA64At, source]

theorem gray16At_wraps (width : Nat) (h : RGBAHeader) (bytes : List Nat) (p : Point)
    (a : Nat) (source : gray16Gray16At width h bytes p = some a) :
    gray16At width h bytes p = some ("Gray16", a) := by
  simp [gray16At, source]

end GoLean.Image
