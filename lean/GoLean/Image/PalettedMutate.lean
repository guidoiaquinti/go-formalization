import GoLean.Image.AlphaMutate
import GoLean.Image.Color.PaletteIndex

namespace GoLean.Image

private def outsidePalette (h : RGBAHeader) (p : Point) : Bool :=
  decide (p.x < h.bounds.lower.x ∨ p.x ≥ h.bounds.upper.x ∨
    p.y < h.bounds.lower.y ∨ p.y ≥ h.bounds.upper.y)

/-- Go 1.27.0 image/image.go:1228–1234. Writes without validating the palette. -/
def palettedSetColorIndex (width : Nat) (h : RGBAHeader) (p : Point) (length : Int)
    (bytes : List Nat) (index : Nat) : RGBAWriteStatus × List Nat :=
  alphaSetAlpha width h p length bytes index

/-- Go 1.27.0 image/image.go:1204–1210. Palette lookup precedes the assignment. -/
def palettedSet (width : Nat) (h : RGBAHeader) (p : Point) (length : Int)
    (bytes : List Nat) (query : Color.PaletteCall) (palette : List Color.PaletteCall) :
    RGBAWriteStatus × List Nat :=
  if outsidePalette h p then (.ok, bytes) else
    match (Color.paletteIndex query palette).2 with
    | .error _ => (.callback, bytes)
    | .ok index => palettedSetColorIndex width h p length bytes (index % 256)

/-- Go 1.27.0 image/image.go:1212–1218. Uses the same palette lookup with RGBA64. -/
def palettedSetRGBA64 (width : Nat) (h : RGBAHeader) (p : Point) (length : Int)
    (bytes : List Nat) (query : Color.PaletteRGBA) (palette : List Color.PaletteCall) :
    RGBAWriteStatus × List Nat :=
  palettedSet width h p length bytes (some (.ok query)) palette

/-- Go 1.27.0 image/image.go:1238–1255. Both branches share the original palette.
The nonempty branch intersects the clipped rectangle again. -/
def palettedSubImage (width : Nat) (h : RGBAHeader) (length : Int) (r : Rectangle)
    (palette : List Color.PaletteCall) : Option (RGBASubview × List Color.PaletteCall) :=
  (alphaSubImage width h length r).map fun view =>
    let bounds := if view.offset.isSome then rectangleIntersect h.bounds view.bounds else view.bounds
    (⟨bounds, view.stride, view.offset⟩, palette)

private def scanRows (width : Nat) (bytes : List Nat) (start stop stride : Int)
    (seen : List Nat) : Nat → Option (List Nat)
  | 0 => some seen
  | rows + 1 =>
    if start < 0 ∨ stop < start ∨ stop > (bytes.length : Int) then none else
      scanRows width bytes (pointAdd width (pt start 0) (pt stride 0)).x
        (pointAdd width (pt stop 0) (pt stride 0)).x stride
        ((bytes.drop start.toNat).take (stop - start).toNat ++ seen) rows

private def scanPalette (seen : List Nat) (index : Nat) :
    List Color.PaletteCall → Except RGBAWriteStatus Bool
  | [] => .ok true
  | entry :: tail =>
    if index ≥ 256 then .error .bounds
    else if !seen.contains index then scanPalette seen (index + 1) tail
    else match entry with
      | some (.ok (_, _, _, a)) =>
        if a.toNat = 65535 then scanPalette seen (index + 1) tail else .ok false
      | _ => .error .callback

/-- Go 1.27.0 image/image.go:1258–1278. Row slices are bounded by capacity.
The bounded test domain uses small rectangle extents and nonwrapping row limits. -/
def palettedOpaque (width : Nat) (h : RGBAHeader) (bytes : List Nat)
    (palette : List Color.PaletteCall) : Except RGBAWriteStatus Bool :=
  match scanRows width bytes 0 (rectangleDx width h.bounds) h.stride []
      (rectangleDy width h.bounds).toNat with
  | none => .error .bounds
  | some seen => scanPalette seen 0 palette

theorem palettedSet_outside (width : Nat) (h : RGBAHeader) (p : Point) (length : Int)
    (bytes : List Nat) (query : Color.PaletteCall) (palette : List Color.PaletteCall)
    (left : p.x < h.bounds.lower.x) :
    palettedSet width h p length bytes query palette = (.ok, bytes) := by
  simp [palettedSet, outsidePalette, left]

theorem palettedSetRGBA64_uses_color (width : Nat) (h : RGBAHeader) (p : Point)
    (length : Int) (bytes : List Nat) (query : Color.PaletteRGBA) (palette : List Color.PaletteCall) :
    palettedSetRGBA64 width h p length bytes query palette =
      palettedSet width h p length bytes (some (.ok query)) palette := rfl

theorem palettedSetColorIndex_outside (width : Nat) (h : RGBAHeader) (p : Point)
    (length : Int) (bytes : List Nat) (index : Nat) (left : p.x < h.bounds.lower.x) :
    palettedSetColorIndex width h p length bytes index = (.ok, bytes) :=
  alphaSetAlpha_outside width h p length bytes index left

theorem palettedSubImage_empty (width : Nat) (h : RGBAHeader) (length : Int) (r : Rectangle)
    (palette : List Color.PaletteCall) (empty : rectangleEmpty (rectangleIntersect r h.bounds) = true) :
    palettedSubImage width h length r palette = some ⟨⟨rectangleIntersect r h.bounds, 0, none⟩, palette⟩ := by
  simp [palettedSubImage, alphaSubImage_empty width h length r empty]

theorem palettedOpaque_no_rows (width : Nat) (h : RGBAHeader) (bytes : List Nat)
    (rows : (rectangleDy width h.bounds).toNat = 0) :
    palettedOpaque width h bytes [] = .ok true := by
  simp [palettedOpaque, rows, scanRows, scanPalette]

end GoLean.Image
