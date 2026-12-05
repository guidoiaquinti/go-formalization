import GoLean.Image.RGBA64Access
import GoLean.Image.RGBAMutate
import GoLean.Image.RectangleRelations

namespace GoLean.Image

private def outside64Bounds (h : RGBAHeader) (p : Point) : Bool :=
  decide (p.x < h.bounds.lower.x ∨ p.x ≥ h.bounds.upper.x ∨
    p.y < h.bounds.lower.y ∨ p.y ≥ h.bounds.upper.y)

private def writeChannels64 (width : Nat) (h : RGBAHeader) (p : Point)
    (bytes channels : List Nat) : RGBAWriteStatus × List Nat :=
  let offset := rgba64PixOffset width h p
  let endOffset := (pointAdd width (pt offset 0) (pt 8 0)).x
  if offset < 0 ∨ endOffset < offset ∨ endOffset > (bytes.length : Int) then (.bounds, bytes)
  else (.ok, bytes.take offset.toNat ++ channels ++ bytes.drop endOffset.toNat)

private def channelBytes (channels : List Nat) : List Nat :=
  channels.flatMap fun channel => [channel / 256 % 256, channel % 256]

/-- Go 1.27.0 image/image.go:293–308. Channels denote four uint16 values. -/
def rgba64SetRGBA64 (width : Nat) (h : RGBAHeader) (p : Point) (bytes channels : List Nat) :
    RGBAWriteStatus × List Nat :=
  if outside64Bounds h p then (.ok, bytes) else
    writeChannels64 width h p bytes (channelBytes channels)

/-- Go 1.27.0 image/image.go:276–291 and image/color/color.go:184–190.
A missing conversion represents a panic in Color.RGBA. -/
def rgba64Set (width : Nat) (h : RGBAHeader) (p : Point) (bytes : List Nat)
    (direct : Bool) (channels : Option (List Nat)) : Nat × (RGBAWriteStatus × List Nat) :=
  if outside64Bounds h p then (0, .ok, bytes)
  else if direct then (0, writeChannels64 width h p bytes (channelBytes (channels.getD [])))
  else match channels with
    | none => (1, .callback, bytes)
    | some c => (1, writeChannels64 width h p bytes (channelBytes c))

/-- Go 1.27.0 image/image.go:311–325. An empty view has a nil pixel slice. -/
def rgba64SubImage (width : Nat) (h : RGBAHeader) (length : Int) (r : Rectangle) :
    Option RGBASubview :=
  let clipped := rectangleIntersect r h.bounds
  if rectangleEmpty clipped then some ⟨clipped, 0, none⟩
  else
    let i := rgba64PixOffset width h clipped.lower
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
              else scanAlpha width bytes (pointAdd width (pt start 0) (pt 8 0)).x stop fuel

private def scanRows (width : Nat) (bytes : List Nat) (start stop stride : Int)
    (columns : Nat) : Nat → Option Bool
  | 0 => some true
  | rows + 1 => do
    if !(← scanAlpha width bytes start stop columns) then return false
    scanRows width bytes (pointAdd width (pt start 0) (pt stride 0)).x
      (pointAdd width (pt stop 0) (pt stride 0)).x stride columns rows

/-- Go 1.27.0 image/image.go:328–343 for small, bounded rectangle extents and
nonwrapping row limits and scan indices. The list models slice length. -/
def rgba64Opaque (width : Nat) (h : RGBAHeader) (bytes : List Nat) : Option Bool :=
  if rectangleEmpty h.bounds then some true else
    let columns := rectangleDx width h.bounds
    let stop := (pointMul width (pt columns 0) 8).x
    scanRows width bytes 6 stop h.stride columns.toNat (rectangleDy width h.bounds).toNat

theorem rgba64Set_outside (width : Nat) (h : RGBAHeader) (p : Point) (bytes : List Nat)
    (direct : Bool) (channels : Option (List Nat)) (left : p.x < h.bounds.lower.x) :
    rgba64Set width h p bytes direct channels = (0, .ok, bytes) := by
  simp [rgba64Set, outside64Bounds, left]

theorem rgba64SetRGBA64_outside (width : Nat) (h : RGBAHeader) (p : Point) (bytes c : List Nat)
    (left : p.x < h.bounds.lower.x) : rgba64SetRGBA64 width h p bytes c = (.ok, bytes) := by
  simp [rgba64SetRGBA64, outside64Bounds, left]

theorem rgba64SubImage_empty (width : Nat) (h : RGBAHeader) (length : Int) (r : Rectangle)
    (empty : rectangleEmpty (rectangleIntersect r h.bounds) = true) :
    rgba64SubImage width h length r = some ⟨rectangleIntersect r h.bounds, 0, none⟩ := by
  simp [rgba64SubImage, empty]

theorem rgba64Opaque_empty (width : Nat) (h : RGBAHeader) (bytes : List Nat)
    (empty : rectangleEmpty h.bounds = true) : rgba64Opaque width h bytes = some true := by
  simp [rgba64Opaque, empty]

end GoLean.Image
