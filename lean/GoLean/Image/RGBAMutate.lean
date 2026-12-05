import GoLean.Image.RGBAAccess
import GoLean.Image.RectangleRelations

namespace GoLean.Image

inductive RGBAWriteStatus where
  | ok | bounds | callback
  deriving Repr

private def outsideBounds (h : RGBAHeader) (p : Point) : Bool :=
  decide (p.x < h.bounds.lower.x ∨ p.x ≥ h.bounds.upper.x ∨
    p.y < h.bounds.lower.y ∨ p.y ≥ h.bounds.upper.y)

private def writeChannels (width : Nat) (h : RGBAHeader) (p : Point)
    (bytes channels : List Nat) : RGBAWriteStatus × List Nat :=
  let offset := rgbaPixOffset width h p
  let endOffset := (pointAdd width (pt offset 0) (pt 4 0)).x
  if offset < 0 ∨ endOffset < offset ∨ endOffset > (bytes.length : Int) then (.bounds, bytes)
  else (.ok, bytes.take offset.toNat ++ channels ++ bytes.drop endOffset.toNat)

/-- Go 1.27.0 image/image.go:180–191. The list includes bytes through capacity. -/
def rgbaSetRGBA (width : Nat) (h : RGBAHeader) (p : Point) (bytes channels : List Nat) :
    RGBAWriteStatus × List Nat :=
  if outsideBounds h p then (.ok, bytes) else writeChannels width h p bytes channels

/-- Go 1.27.0 image/image.go:168–178. Channels denote four uint16 values. -/
def rgbaSetRGBA64 (width : Nat) (h : RGBAHeader) (p : Point) (bytes channels : List Nat) :
    RGBAWriteStatus × List Nat :=
  if outsideBounds h p then (.ok, bytes) else
    writeChannels width h p bytes (channels.map (· / 256))

/-- Go 1.27.0 image/image.go:155–166 and image/color/color.go:176–182.
A missing conversion represents a panic in Color.RGBA. -/
def rgbaSet (width : Nat) (h : RGBAHeader) (p : Point) (bytes : List Nat)
    (direct : Bool) (channels : Option (List Nat)) : Nat × (RGBAWriteStatus × List Nat) :=
  if outsideBounds h p then (0, .ok, bytes)
  else if direct then (0, writeChannels width h p bytes (channels.getD []))
  else match channels with
    | none => (1, .callback, bytes)
    | some c => (1, writeChannels width h p bytes (c.map fun x => x / 256 % 256))

structure RGBASubview where
  bounds : Rectangle
  stride : Int
  offset : Option Int

/-- Go 1.27.0 image/image.go:194–208. An empty view has a nil pixel slice. -/
def rgbaSubImage (width : Nat) (h : RGBAHeader) (length : Int) (r : Rectangle) :
    Option RGBASubview :=
  let clipped := rectangleIntersect r h.bounds
  if rectangleEmpty clipped then some ⟨clipped, 0, none⟩
  else
    let i := rgbaPixOffset width h clipped.lower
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
        else scanAlpha width bytes (pointAdd width (pt start 0) (pt 4 0)).x stop fuel

private def scanRows (width : Nat) (bytes : List Nat) (start stop stride : Int)
    (columns : Nat) : Nat → Option Bool
  | 0 => some true
  | rows + 1 => do
    if !(← scanAlpha width bytes start stop columns) then return false
    scanRows width bytes (pointAdd width (pt start 0) (pt stride 0)).x
      (pointAdd width (pt stop 0) (pt stride 0)).x stride columns rows

/-- Go 1.27.0 image/image.go:211–226 for small, bounded rectangle extents and
nonwrapping row limits and scan indices. The list models slice length. -/
def rgbaOpaque (width : Nat) (h : RGBAHeader) (bytes : List Nat) : Option Bool :=
  if rectangleEmpty h.bounds then some true else
    let columns := rectangleDx width h.bounds
    let stop := (pointMul width (pt columns 0) 4).x
    scanRows width bytes 3 stop h.stride columns.toNat (rectangleDy width h.bounds).toNat

theorem rgbaSet_outside (width : Nat) (h : RGBAHeader) (p : Point) (bytes : List Nat)
    (direct : Bool) (channels : Option (List Nat)) (left : p.x < h.bounds.lower.x) :
    rgbaSet width h p bytes direct channels = (0, .ok, bytes) := by
  simp [rgbaSet, outsideBounds, left]

theorem rgbaSetRGBA_outside (width : Nat) (h : RGBAHeader) (p : Point) (bytes c : List Nat)
    (left : p.x < h.bounds.lower.x) : rgbaSetRGBA width h p bytes c = (.ok, bytes) := by
  simp [rgbaSetRGBA, outsideBounds, left]

theorem rgbaSetRGBA64_outside (width : Nat) (h : RGBAHeader) (p : Point) (bytes c : List Nat)
    (left : p.x < h.bounds.lower.x) : rgbaSetRGBA64 width h p bytes c = (.ok, bytes) := by
  simp [rgbaSetRGBA64, outsideBounds, left]

theorem rgbaSubImage_empty (width : Nat) (h : RGBAHeader) (length : Int) (r : Rectangle)
    (empty : rectangleEmpty (rectangleIntersect r h.bounds) = true) :
    rgbaSubImage width h length r = some ⟨rectangleIntersect r h.bounds, 0, none⟩ := by
  simp [rgbaSubImage, empty]

theorem rgbaOpaque_empty (width : Nat) (h : RGBAHeader) (bytes : List Nat)
    (empty : rectangleEmpty h.bounds = true) : rgbaOpaque width h bytes = some true := by
  simp [rgbaOpaque, empty]

end GoLean.Image
