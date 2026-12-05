import GoLean.Image.RGBAAccess
import GoLean.Image.Color.CMYK

namespace GoLean.Image

/-- Go 1.27.0 image/image.go:1142–1148. Like NewRGBA, the allocation uses four bytes per pixel. -/
def newCMYK (width : Nat) (r : Rectangle) : Option RGBAAllocation :=
  newRGBA width r

/-- Go 1.27.0 image/image.go:1052. The tag denotes the standard CMYK model. -/
def cmykColorModel (_ : RGBAHeader) : String := "CMYK"

/-- Go 1.27.0 image/image.go:1054. -/
def cmykBounds (header : RGBAHeader) : Rectangle := header.bounds

/-- Go 1.27.0 image/image.go:1076–1078. Uses the same four-byte layout as RGBA. -/
def cmykPixOffset (width : Nat) (header : RGBAHeader) (p : Point) : Int :=
  rgbaPixOffset width header p

/-- Go 1.27.0 image/image.go:1065–1072. Reads the four ink bytes directly. -/
def cmykCMYKAt (width : Nat) (header : RGBAHeader) (backing : List Nat)
    (p : Point) : Option RGBAChannels :=
  rgbaRGBAAt width header backing p

/-- Go 1.27.0 image/image.go:1060–1063. The color.CMYK helper converts ink to RGB and sets full alpha. Its outputs fit in uint16. -/
def cmykRGBA64At (width : Nat) (header : RGBAHeader) (backing : List Nat)
    (p : Point) : Option RGBAChannels := do
  let c ← cmykCMYKAt width header backing p
  let byte := BitVec.ofNat 8
  let (r, g, b, a) := Color.cmykRGBA (byte c.r) (byte c.g) (byte c.b) (byte c.a)
  return ⟨r.toNat, g.toNat, b.toNat, a.toNat⟩

/-- Go 1.27.0 image/image.go:1056–1058. The interface wraps a CMYK value. -/
def cmykAt (width : Nat) (header : RGBAHeader) (backing : List Nat)
    (p : Point) : Option (String × RGBAChannels) :=
  (cmykCMYKAt width header backing p).map fun c => ("CMYK", c)

theorem newCMYK_checked_length (width : Nat) (r : Rectangle)
    (failed : pixelBufferLength width 4 r = none) : newCMYK width r = none :=
  newRGBA_checked_length width r failed

theorem cmykBounds_preserves (header : RGBAHeader) : cmykBounds header = header.bounds := rfl
theorem cmykColorModel_tag (header : RGBAHeader) : cmykColorModel header = "CMYK" := rfl

theorem cmykPixOffset_axes (width : Nat) (header : RGBAHeader) (p : Point) :
    cmykPixOffset width header p =
      (pointAdd width
        (pointMul width (pt (pointSub width p header.bounds.lower).y 0) header.stride)
        (pointMul width (pt (pointSub width p header.bounds.lower).x 0) 4)).x := rfl

theorem cmykCMYKAt_left (width : Nat) (header : RGBAHeader) (backing : List Nat) (p : Point)
    (left : p.x < header.bounds.lower.x) :
    cmykCMYKAt width header backing p = some ⟨0, 0, 0, 0⟩ :=
  rgbaRGBAAt_left width header backing p left

theorem cmykRGBA64At_converts (width : Nat) (header : RGBAHeader) (backing : List Nat)
    (p : Point) (c : RGBAChannels) (source : cmykCMYKAt width header backing p = some c) :
    let channel := fun ink => 257 * (255 - ink % 256) * (255 - c.a % 256) / 255
    cmykRGBA64At width header backing p =
      some ⟨channel c.r, channel c.g, channel c.b, 65535⟩ := by
  simpa [cmykRGBA64At, source, BitVec.toNat_ofNat] using
    congrArg (fun (t : Nat × Nat × Nat × Nat) =>
      some (⟨t.1, t.2.1, t.2.2.1, t.2.2.2⟩ : RGBAChannels))
      (Color.cmykRGBA_spec (BitVec.ofNat 8 c.r) (BitVec.ofNat 8 c.g)
        (BitVec.ofNat 8 c.b) (BitVec.ofNat 8 c.a))

theorem cmykAt_wraps (width : Nat) (header : RGBAHeader) (backing : List Nat)
    (p : Point) (c : RGBAChannels) (source : cmykCMYKAt width header backing p = some c) :
    cmykAt width header backing p = some ("CMYK", c) := by
  simp [cmykAt, source]

end GoLean.Image
