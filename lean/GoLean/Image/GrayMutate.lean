import GoLean.Image.AlphaMutate
import GoLean.Image.Color.GrayModel

namespace GoLean.Image

private def outsideGray (h : RGBAHeader) (p : Point) : Bool :=
  decide (p.x < h.bounds.lower.x ∨ p.x ≥ h.bounds.upper.x ∨
    p.y < h.bounds.lower.y ∨ p.y ≥ h.bounds.upper.y)

/-- Go 1.27.0 image/image.go:901–907. The one-byte layout shares the Alpha write rule. -/
def graySetGray (width : Nat) (h : RGBAHeader) (p : Point) (length : Int)
    (bytes : List Nat) (gray : Nat) : RGBAWriteStatus × List Nat :=
  alphaSetAlpha width h p length bytes gray

/-- Go 1.27.0 image/image.go:883–889. Conversion occurs before the index assignment. -/
def graySet (width : Nat) (h : RGBAHeader) (p : Point) (length : Int)
    (bytes : List Nat) (input : Color.GrayInput) : Nat × (RGBAWriteStatus × List Nat) :=
  if outsideGray h p then (0, .ok, bytes)
  else
    let (converted, calls) := Color.grayModel input
    match converted with
    | none => (calls, .callback, bytes)
    | some gray => (calls, graySetGray width h p length bytes gray)

/-- Go 1.27.0 image/image.go:891–899. Channels denote uint16 values.
The weighted sum with its rounding constant fits uint32 in this domain. -/
def graySetRGBA64 (width : Nat) (h : RGBAHeader) (p : Point) (length : Int)
    (bytes : List Nat) (r g b : Nat) : RGBAWriteStatus × List Nat :=
  let gray := (19595 * r + 38470 * g + 7471 * b + 32768) / 16777216
  graySetGray width h p length bytes gray

/-- Go 1.27.0 image/image.go:911–925. Uses one-byte offsets. -/
def graySubImage (width : Nat) (h : RGBAHeader) (length : Int) (r : Rectangle) :
    Option RGBASubview :=
  alphaSubImage width h length r

/-- Go 1.27.0 image/image.go:928–930. Does not read the receiver. -/
def grayOpaque (_ : Option RGBAHeader) : Bool := true

theorem graySet_outside (width : Nat) (h : RGBAHeader) (p : Point) (length : Int)
    (bytes : List Nat) (input : Color.GrayInput) (left : p.x < h.bounds.lower.x) :
    graySet width h p length bytes input = (0, .ok, bytes) := by
  simp [graySet, outsideGray, left]

theorem graySetGray_outside (width : Nat) (h : RGBAHeader) (p : Point) (length : Int)
    (bytes : List Nat) (gray : Nat) (left : p.x < h.bounds.lower.x) :
    graySetGray width h p length bytes gray = (.ok, bytes) :=
  alphaSetAlpha_outside width h p length bytes gray left

theorem graySetRGBA64_formula (width : Nat) (h : RGBAHeader) (p : Point) (length : Int)
    (bytes : List Nat) (r g b : Nat) :
    graySetRGBA64 width h p length bytes r g b =
      graySetGray width h p length bytes ((19595 * r + 38470 * g + 7471 * b + 32768) / 16777216) := rfl

theorem graySubImage_empty (width : Nat) (h : RGBAHeader) (length : Int) (r : Rectangle)
    (empty : rectangleEmpty (rectangleIntersect r h.bounds) = true) :
    graySubImage width h length r = some ⟨rectangleIntersect r h.bounds, 0, none⟩ :=
  alphaSubImage_empty width h length r empty

theorem grayOpaque_true (h : Option RGBAHeader) : grayOpaque h = true := rfl

end GoLean.Image
