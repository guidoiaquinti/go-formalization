import GoLean.Image.RGBAAccess
import GoLean.Image.Color.NRGBA

namespace GoLean.Image

/-- Go 1.27.0 image/image.go:473–479. Like NewRGBA, the allocation uses four bytes per pixel. -/
def newNRGBA (width : Nat) (r : Rectangle) : Option RGBAAllocation :=
  newRGBA width r

/-- Go 1.27.0 image/image.go:365. The tag denotes the standard NRGBA model. -/
def nrgbaColorModel (_ : RGBAHeader) : String := "NRGBA"

/-- Go 1.27.0 image/image.go:367. -/
def nrgbaBounds (header : RGBAHeader) : Rectangle := header.bounds

/-- Go 1.27.0 image/image.go:389–391. Uses the same four-byte layout as RGBA. -/
def nrgbaPixOffset (width : Nat) (header : RGBAHeader) (p : Point) : Int :=
  rgbaPixOffset width header p

/-- Go 1.27.0 image/image.go:378–385. Reads the bytes directly without premultiplication. -/
def nrgbaNRGBAAt (width : Nat) (header : RGBAHeader) (backing : List Nat)
    (p : Point) : Option RGBAChannels :=
  rgbaRGBAAt width header backing p

/-- Go 1.27.0 image/image.go:373–376. The color.NRGBA helper premultiplies the
color channels and expands alpha. Its outputs already fit in uint16. -/
def nrgbaRGBA64At (width : Nat) (header : RGBAHeader) (backing : List Nat)
    (p : Point) : Option RGBAChannels := do
  let c ← nrgbaNRGBAAt width header backing p
  let byte := BitVec.ofNat 8
  let (r, g, b, a) := Color.nrgbaRGBA (byte c.r) (byte c.g) (byte c.b) (byte c.a)
  return ⟨r, g, b, a⟩

/-- Go 1.27.0 image/image.go:369–371. The interface wraps an NRGBA value. -/
def nrgbaAt (width : Nat) (header : RGBAHeader) (backing : List Nat)
    (p : Point) : Option (String × RGBAChannels) :=
  (nrgbaNRGBAAt width header backing p).map fun c => ("NRGBA", c)

theorem newNRGBA_checked_length (width : Nat) (r : Rectangle)
    (failed : pixelBufferLength width 4 r = none) : newNRGBA width r = none :=
  newRGBA_checked_length width r failed

theorem nrgbaBounds_preserves (header : RGBAHeader) : nrgbaBounds header = header.bounds := rfl
theorem nrgbaColorModel_tag (header : RGBAHeader) : nrgbaColorModel header = "NRGBA" := rfl

theorem nrgbaPixOffset_axes (width : Nat) (header : RGBAHeader) (p : Point) :
    nrgbaPixOffset width header p =
      (pointAdd width
        (pointMul width (pt (pointSub width p header.bounds.lower).y 0) header.stride)
        (pointMul width (pt (pointSub width p header.bounds.lower).x 0) 4)).x := rfl

theorem nrgbaNRGBAAt_left (width : Nat) (header : RGBAHeader) (backing : List Nat) (p : Point)
    (left : p.x < header.bounds.lower.x) :
    nrgbaNRGBAAt width header backing p = some ⟨0, 0, 0, 0⟩ :=
  rgbaRGBAAt_left width header backing p left

theorem nrgbaRGBA64At_premultiplies (width : Nat) (header : RGBAHeader) (backing : List Nat)
    (p : Point) (c : RGBAChannels) (source : nrgbaNRGBAAt width header backing p = some c) :
    let a := c.a % 256
    let premultiply := fun channel => channel % 256 * a + 2 * (channel % 256 * a) / 255
    nrgbaRGBA64At width header backing p =
      some ⟨premultiply c.r, premultiply c.g, premultiply c.b, a * 257⟩ := by
  simp [nrgbaRGBA64At, source, Color.nrgbaRGBA_spec, BitVec.toNat_ofNat]

theorem nrgbaAt_wraps (width : Nat) (header : RGBAHeader) (backing : List Nat)
    (p : Point) (c : RGBAChannels) (source : nrgbaNRGBAAt width header backing p = some c) :
    nrgbaAt width header backing p = some ("NRGBA", c) := by
  simp [nrgbaAt, source]

end GoLean.Image
