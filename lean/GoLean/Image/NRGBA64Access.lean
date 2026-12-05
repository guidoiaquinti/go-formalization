import GoLean.Image.RGBA64Access
import GoLean.Image.Color.NRGBA64

namespace GoLean.Image

/-- Go 1.27.0 image/image.go:617–623. Like NewRGBA64, the allocation uses eight bytes per pixel. -/
def newNRGBA64 (width : Nat) (r : Rectangle) : Option RGBAAllocation :=
  newRGBA64 width r

/-- Go 1.27.0 image/image.go:492. The tag denotes the standard NRGBA64 model. -/
def nrgba64ColorModel (_ : RGBAHeader) : String := "NRGBA64"

/-- Go 1.27.0 image/image.go:494. -/
def nrgba64Bounds (header : RGBAHeader) : Rectangle := header.bounds

/-- Go 1.27.0 image/image.go:521–523. Uses the same eight-byte layout as RGBA64. -/
def nrgba64PixOffset (width : Nat) (header : RGBAHeader) (p : Point) : Int :=
  rgba64PixOffset width header p

/-- Go 1.27.0 image/image.go:505–517. Decodes four big-endian channel pairs without premultiplication. -/
def nrgba64NRGBA64At (width : Nat) (header : RGBAHeader) (backing : List Nat)
    (p : Point) : Option RGBAChannels :=
  rgba64RGBA64At width header backing p

/-- Go 1.27.0 image/image.go:500–503. The color.NRGBA64 helper premultiplies the
color channels and leaves alpha unchanged. Its outputs already fit in uint16. -/
def nrgba64RGBA64At (width : Nat) (header : RGBAHeader) (backing : List Nat)
    (p : Point) : Option RGBAChannels := do
  let c ← nrgba64NRGBA64At width header backing p
  let word := BitVec.ofNat 16
  let (r, g, b, a) := Color.nrgba64RGBA (word c.r) (word c.g) (word c.b) (word c.a)
  return ⟨r.toNat, g.toNat, b.toNat, a.toNat⟩

/-- Go 1.27.0 image/image.go:496–498. The interface wraps an NRGBA64 value. -/
def nrgba64At (width : Nat) (header : RGBAHeader) (backing : List Nat)
    (p : Point) : Option (String × RGBAChannels) :=
  (nrgba64NRGBA64At width header backing p).map fun c => ("NRGBA64", c)

theorem newNRGBA64_checked_length (width : Nat) (r : Rectangle)
    (failed : pixelBufferLength width 8 r = none) : newNRGBA64 width r = none :=
  newRGBA64_checked_length width r failed

theorem nrgba64Bounds_preserves (header : RGBAHeader) : nrgba64Bounds header = header.bounds := rfl
theorem nrgba64ColorModel_tag (header : RGBAHeader) : nrgba64ColorModel header = "NRGBA64" := rfl

theorem nrgba64PixOffset_axes (width : Nat) (header : RGBAHeader) (p : Point) :
    nrgba64PixOffset width header p =
      (pointAdd width
        (pointMul width (pt (pointSub width p header.bounds.lower).y 0) header.stride)
        (pointMul width (pt (pointSub width p header.bounds.lower).x 0) 8)).x := rfl

theorem nrgba64NRGBA64At_left (width : Nat) (header : RGBAHeader) (backing : List Nat) (p : Point)
    (left : p.x < header.bounds.lower.x) :
    nrgba64NRGBA64At width header backing p = some ⟨0, 0, 0, 0⟩ :=
  rgba64RGBA64At_left width header backing p left

theorem nrgba64RGBA64At_premultiplies (width : Nat) (header : RGBAHeader) (backing : List Nat)
    (p : Point) (c : RGBAChannels) (source : nrgba64NRGBA64At width header backing p = some c) :
    let a := c.a % 65536
    let premultiply := fun channel => channel % 65536 * a / 65535
    nrgba64RGBA64At width header backing p =
      some ⟨premultiply c.r, premultiply c.g, premultiply c.b, a⟩ := by
  simpa [nrgba64RGBA64At, source, BitVec.toNat_ofNat] using
    congrArg (fun (t : Nat × Nat × Nat × Nat) =>
      some (⟨t.1, t.2.1, t.2.2.1, t.2.2.2⟩ : RGBAChannels))
      (Color.nrgba64RGBA_spec (BitVec.ofNat 16 c.r) (BitVec.ofNat 16 c.g)
        (BitVec.ofNat 16 c.b) (BitVec.ofNat 16 c.a))

theorem nrgba64At_wraps (width : Nat) (header : RGBAHeader) (backing : List Nat)
    (p : Point) (c : RGBAChannels) (source : nrgba64NRGBA64At width header backing p = some c) :
    nrgba64At width header backing p = some ("NRGBA64", c) := by
  simp [nrgba64At, source]

end GoLean.Image
