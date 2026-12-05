import GoLean.Image.Alpha16Access
import GoLean.Image.Color.Alpha16Model
import GoLean.Image.RGBAMutate

namespace GoLean.Image

private def outsideBounds (h : RGBAHeader) (p : Point) : Bool :=
  decide (p.x < h.bounds.lower.x ∨ p.x ≥ h.bounds.upper.x ∨
    p.y < h.bounds.lower.y ∨ p.y ≥ h.bounds.upper.y)

/-- Go 1.27.0 image/image.go:790–797. Index assignments are bounded by length. -/
def alpha16SetAlpha16 (width : Nat) (h : RGBAHeader) (p : Point) (length : Int)
    (bytes : List Nat) (alpha : Nat) : RGBAWriteStatus × List Nat :=
  if outsideBounds h p then (.ok, bytes) else
    let i := alpha16PixOffset width h p
    if i < 0 ∨ i ≥ length then (.bounds, bytes)
    else
      let updated := bytes.set i.toNat (alpha / 256)
      let j := (pointAdd width (pt i 0) (pt 1 0)).x
      if j < 0 ∨ j ≥ length then (.bounds, updated)
      else (.ok, updated.set j.toNat (alpha % 256))

/-- Go 1.27.0 image/image.go:781–788. Stores both alpha bytes. -/
def alpha16SetRGBA64 (width : Nat) (h : RGBAHeader) (p : Point) (length : Int)
    (bytes : List Nat) (alpha : Nat) : RGBAWriteStatus × List Nat :=
  alpha16SetAlpha16 width h p length bytes alpha

/-- Go 1.27.0 image/image.go:771–778. Color conversion precedes the index assignment. -/
def alpha16Set (width : Nat) (h : RGBAHeader) (p : Point) (length : Int)
    (bytes : List Nat) (input : Color.Alpha16Input) : Nat × (RGBAWriteStatus × List Nat) :=
  if outsideBounds h p then (0, .ok, bytes)
  else
    let (converted, calls) := Color.alpha16Model input
    match converted with
    | none => (calls, .callback, bytes)
    | some a => (calls, alpha16SetAlpha16 width h p length bytes a)

/-- Go 1.27.0 image/image.go:801–815. An empty view has a nil pixel slice. -/
def alpha16SubImage (width : Nat) (h : RGBAHeader) (length : Int) (r : Rectangle) :
    Option RGBASubview :=
  let clipped := rectangleIntersect r h.bounds
  if rectangleEmpty clipped then some ⟨clipped, 0, none⟩
  else
    let i := alpha16PixOffset width h clipped.lower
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
        else
          let next := (pointAdd width (pt start 0) (pt 1 0)).x
          if next < 0 then none else
            match bytes[next.toNat]? with
            | none => none
            | some second =>
              if second != 255 then some false
              else scanAlpha width bytes (pointAdd width (pt start 0) (pt 2 0)).x stop fuel

private def scanRows (width : Nat) (bytes : List Nat) (start stop stride : Int)
    (columns : Nat) : Nat → Option Bool
  | 0 => some true
  | rows + 1 => do
    if !(← scanAlpha width bytes start stop columns) then return false
    scanRows width bytes (pointAdd width (pt start 0) (pt stride 0)).x
      (pointAdd width (pt stop 0) (pt stride 0)).x stride columns rows

/-- Go 1.27.0 image/image.go:818–833 for small, bounded rectangle extents and
nonwrapping row limits and scan indices. The list models slice length. -/
def alpha16Opaque (width : Nat) (h : RGBAHeader) (bytes : List Nat) : Option Bool :=
  if rectangleEmpty h.bounds then some true else
    let columns := rectangleDx width h.bounds
    let stop := (pointMul width (pt columns 0) 2).x
    scanRows width bytes 0 stop h.stride columns.toNat (rectangleDy width h.bounds).toNat

theorem alpha16Set_outside (width : Nat) (h : RGBAHeader) (p : Point) (length : Int)
    (bytes : List Nat) (input : Color.Alpha16Input) (left : p.x < h.bounds.lower.x) :
    alpha16Set width h p length bytes input = (0, .ok, bytes) := by
  simp [alpha16Set, outsideBounds, left]

theorem alpha16SetAlpha16_outside (width : Nat) (h : RGBAHeader) (p : Point) (length : Int)
    (bytes : List Nat) (a : Nat) (left : p.x < h.bounds.lower.x) :
    alpha16SetAlpha16 width h p length bytes a = (.ok, bytes) := by
  simp [alpha16SetAlpha16, outsideBounds, left]

theorem alpha16SetAlpha16_partial (width : Nat) (h : RGBAHeader) (p : Point)
    (length : Int) (bytes : List Nat) (a : Nat)
    (inside : outsideBounds h p = false)
    (first : ¬ (alpha16PixOffset width h p < 0 ∨ alpha16PixOffset width h p ≥ length))
    (second : let j := (pointAdd width (pt (alpha16PixOffset width h p) 0) (pt 1 0)).x
              j < 0 ∨ j ≥ length) :
    alpha16SetAlpha16 width h p length bytes a =
      (.bounds, bytes.set (alpha16PixOffset width h p).toNat (a / 256)) := by
  dsimp only at second
  simp [alpha16SetAlpha16, inside, first, second]

theorem alpha16SetRGBA64_alpha (width : Nat) (h : RGBAHeader) (p : Point) (length : Int)
    (bytes : List Nat) (a : Nat) :
    alpha16SetRGBA64 width h p length bytes a = alpha16SetAlpha16 width h p length bytes a := rfl

theorem alpha16SubImage_empty (width : Nat) (h : RGBAHeader) (length : Int) (r : Rectangle)
    (empty : rectangleEmpty (rectangleIntersect r h.bounds) = true) :
    alpha16SubImage width h length r = some ⟨rectangleIntersect r h.bounds, 0, none⟩ := by
  simp [alpha16SubImage, empty]

theorem alpha16Opaque_empty (width : Nat) (h : RGBAHeader) (bytes : List Nat)
    (empty : rectangleEmpty h.bounds = true) : alpha16Opaque width h bytes = some true := by
  simp [alpha16Opaque, empty]

end GoLean.Image
