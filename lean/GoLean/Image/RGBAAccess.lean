import GoLean.Image.BufferLength

namespace GoLean.Image

structure RGBAHeader where
  bounds : Rectangle
  stride : Int

structure RGBAAllocation where
  header : RGBAHeader
  length : Int
  fill : Nat

/-- Go 1.27.0 image/image.go:229–235. The buffer has equal length and capacity
and is filled with zeros. Successful allocation is assumed for modeled lengths. -/
def newRGBA (width : Nat) (r : Rectangle) : Option RGBAAllocation := do
  let length ← pixelBufferLength width 4 r
  let stride := (pointMul width (pt (rectangleDx width r) 0) 4).x
  return ⟨⟨r, stride⟩, length, 0⟩

/-- Go 1.27.0 image/image.go:114. The tag denotes the standard RGBA model. -/
def rgbaColorModel (_ : RGBAHeader) : String := "RGBA"

/-- Go 1.27.0 image/image.go:116. -/
def rgbaBounds (header : RGBAHeader) : Rectangle := header.bounds

/-- Go 1.27.0 image/image.go:151–153. Width applies at each arithmetic step. -/
def rgbaPixOffset (width : Nat) (header : RGBAHeader) (p : Point) : Int :=
  let displacement := pointSub width p header.bounds.lower
  let row := pointMul width (pt displacement.y 0) header.stride
  let column := pointMul width (pt displacement.x 0) 4
  (pointAdd width row column).x

structure RGBAChannels where
  r : Nat
  g : Nat
  b : Nat
  a : Nat

private def outside (header : RGBAHeader) (p : Point) : Prop :=
  p.x < header.bounds.lower.x ∨ p.x ≥ header.bounds.upper.x ∨
    p.y < header.bounds.lower.y ∨ p.y ≥ header.bounds.upper.y

private instance (header : RGBAHeader) (p : Point) : Decidable (outside header p) :=
  inferInstanceAs (Decidable (_ ∨ _ ∨ _ ∨ _))

/-- Go 1.27.0 image/image.go:140–147. The backing list includes bytes past
the slice length through capacity. Failure denotes the slice bounds panic. -/
def rgbaRGBAAt (width : Nat) (header : RGBAHeader) (backing : List Nat)
    (p : Point) : Option RGBAChannels := do
  if outside header p then return ⟨0, 0, 0, 0⟩
  let i := rgbaPixOffset width header p
  let j := (pointAdd width (pt i 0) (pt 4 0)).x
  if i < 0 ∨ j < i ∨ j > (backing.length : Int) then none else
    return ⟨backing[i.toNat]!, backing[i.toNat + 1]!, backing[i.toNat + 2]!, backing[i.toNat + 3]!⟩

/-- Go 1.27.0 image/image.go:122–138. Replicates each byte into both bytes of
the corresponding uint16 channel. -/
def rgbaRGBA64At (width : Nat) (header : RGBAHeader) (backing : List Nat)
    (p : Point) : Option RGBAChannels := do
  let c ← rgbaRGBAAt width header backing p
  return ⟨257 * c.r, 257 * c.g, 257 * c.b, 257 * c.a⟩

/-- Go 1.27.0 image/image.go:118–120. The interface wraps an RGBA value. -/
def rgbaAt (width : Nat) (header : RGBAHeader) (backing : List Nat)
    (p : Point) : Option (String × RGBAChannels) :=
  (rgbaRGBAAt width header backing p).map fun c => ("RGBA", c)

theorem newRGBA_checked_length (width : Nat) (r : Rectangle)
    (failed : pixelBufferLength width 4 r = none) : newRGBA width r = none := by
  simp [newRGBA, failed]

theorem rgbaBounds_preserves (header : RGBAHeader) : rgbaBounds header = header.bounds := rfl
theorem rgbaColorModel_tag (header : RGBAHeader) : rgbaColorModel header = "RGBA" := rfl

theorem rgbaPixOffset_axes (width : Nat) (header : RGBAHeader) (p : Point) :
    rgbaPixOffset width header p =
      (pointAdd width
        (pointMul width (pt (pointSub width p header.bounds.lower).y 0) header.stride)
        (pointMul width (pt (pointSub width p header.bounds.lower).x 0) 4)).x := rfl

theorem rgbaRGBAAt_left (width : Nat) (header : RGBAHeader) (backing : List Nat) (p : Point)
    (left : p.x < header.bounds.lower.x) :
    rgbaRGBAAt width header backing p = some ⟨0, 0, 0, 0⟩ := by
  simp [rgbaRGBAAt, outside, left]

theorem rgbaRGBA64At_expands (width : Nat) (header : RGBAHeader) (backing : List Nat)
    (p : Point) (c : RGBAChannels) (source : rgbaRGBAAt width header backing p = some c) :
    rgbaRGBA64At width header backing p = some ⟨257 * c.r, 257 * c.g, 257 * c.b, 257 * c.a⟩ := by
  simp [rgbaRGBA64At, source]

theorem rgbaAt_wraps (width : Nat) (header : RGBAHeader) (backing : List Nat)
    (p : Point) (c : RGBAChannels) (source : rgbaRGBAAt width header backing p = some c) :
    rgbaAt width header backing p = some ("RGBA", c) := by
  simp [rgbaAt, source]

end GoLean.Image
