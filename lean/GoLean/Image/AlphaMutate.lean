import GoLean.Image.AlphaAccess
import GoLean.Image.Color.AlphaModel
import GoLean.Image.RGBAMutate

namespace GoLean.Image

private def outsideBounds (h : RGBAHeader) (p : Point) : Bool :=
  decide (p.x < h.bounds.lower.x ∨ p.x ≥ h.bounds.upper.x ∨
    p.y < h.bounds.lower.y ∨ p.y ≥ h.bounds.upper.y)

/-- Go 1.27.0 image/image.go:680–686. Index assignments are bounded by length. -/
def alphaSetAlpha (width : Nat) (h : RGBAHeader) (p : Point) (length : Int)
    (bytes : List Nat) (alpha : Nat) : RGBAWriteStatus × List Nat :=
  if outsideBounds h p then (.ok, bytes) else
    let i := alphaPixOffset width h p
    if i < 0 ∨ i ≥ length then (.bounds, bytes)
    else (.ok, bytes.set i.toNat alpha)

/-- Go 1.27.0 image/image.go:672–678. Stores the high byte of alpha. -/
def alphaSetRGBA64 (width : Nat) (h : RGBAHeader) (p : Point) (length : Int)
    (bytes : List Nat) (alpha : Nat) : RGBAWriteStatus × List Nat :=
  alphaSetAlpha width h p length bytes (alpha / 256)

/-- Go 1.27.0 image/image.go:664–670. Color conversion precedes the index assignment. -/
def alphaSet (width : Nat) (h : RGBAHeader) (p : Point) (length : Int)
    (bytes : List Nat) (input : Color.AlphaInput) : Nat × (RGBAWriteStatus × List Nat) :=
  if outsideBounds h p then (0, .ok, bytes)
  else
    let (converted, calls) := Color.alphaModel input
    match converted with
    | none => (calls, .callback, bytes)
    | some a => (calls, alphaSetAlpha width h p length bytes a)

/-- Go 1.27.0 image/image.go:690–704. An empty view has a nil pixel slice. -/
def alphaSubImage (width : Nat) (h : RGBAHeader) (length : Int) (r : Rectangle) :
    Option RGBASubview :=
  let clipped := rectangleIntersect r h.bounds
  if rectangleEmpty clipped then some ⟨clipped, 0, none⟩
  else
    let i := alphaPixOffset width h clipped.lower
    if i < 0 ∨ i > length then none
    else some ⟨clipped, h.stride, some i⟩

private def scanAlpha (width : Nat) (bytes : List Nat) (start stop : Int) : Nat → Option Bool
  | 0 => some true
  | fuel + 1 =>
    if start ≥ stop then some true
    else if start < 0 then none
    else
      match bytes[start.toNat]? with
      | none => none
      | some byte =>
        if byte != 255 then some false
        else scanAlpha width bytes (pointAdd width (pt start 0) (pt 1 0)).x stop fuel

private def scanRows (width : Nat) (bytes : List Nat) (start stop stride : Int)
    (columns : Nat) : Nat → Option Bool
  | 0 => some true
  | rows + 1 => do
    if !(← scanAlpha width bytes start stop columns) then return false
    scanRows width bytes (pointAdd width (pt start 0) (pt stride 0)).x
      (pointAdd width (pt stop 0) (pt stride 0)).x stride columns rows

/-- Go 1.27.0 image/image.go:707–722 for small, bounded rectangle extents and
nonwrapping row limits and scan indices. The list models slice length. -/
def alphaOpaque (width : Nat) (h : RGBAHeader) (bytes : List Nat) : Option Bool :=
  if rectangleEmpty h.bounds then some true else
    let columns := rectangleDx width h.bounds
    let stop := columns
    scanRows width bytes 0 stop h.stride columns.toNat (rectangleDy width h.bounds).toNat

theorem alphaSet_outside (width : Nat) (h : RGBAHeader) (p : Point) (length : Int)
    (bytes : List Nat) (input : Color.AlphaInput) (left : p.x < h.bounds.lower.x) :
    alphaSet width h p length bytes input = (0, .ok, bytes) := by
  simp [alphaSet, outsideBounds, left]

theorem alphaSetAlpha_outside (width : Nat) (h : RGBAHeader) (p : Point) (length : Int)
    (bytes : List Nat) (a : Nat) (left : p.x < h.bounds.lower.x) :
    alphaSetAlpha width h p length bytes a = (.ok, bytes) := by
  simp [alphaSetAlpha, outsideBounds, left]

theorem alphaSetRGBA64_high (width : Nat) (h : RGBAHeader) (p : Point) (length : Int)
    (bytes : List Nat) (a : Nat) :
    alphaSetRGBA64 width h p length bytes a = alphaSetAlpha width h p length bytes (a / 256) := rfl

theorem alphaSubImage_empty (width : Nat) (h : RGBAHeader) (length : Int) (r : Rectangle)
    (empty : rectangleEmpty (rectangleIntersect r h.bounds) = true) :
    alphaSubImage width h length r = some ⟨rectangleIntersect r h.bounds, 0, none⟩ := by
  simp [alphaSubImage, empty]

theorem alphaOpaque_empty (width : Nat) (h : RGBAHeader) (bytes : List Nat)
    (empty : rectangleEmpty h.bounds = true) : alphaOpaque width h bytes = some true := by
  simp [alphaOpaque, empty]

end GoLean.Image
