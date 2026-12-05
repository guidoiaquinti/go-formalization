import GoLean.Image.RGBAAccess

namespace GoLean.Image

/-- Go 1.27.0 image/image.go:346–352. The buffer has equal length and capacity
and is filled with zeros. Successful allocation is assumed for modeled lengths. -/
def newRGBA64 (width : Nat) (r : Rectangle) : Option RGBAAllocation := do
  let length ← pixelBufferLength width 8 r
  let stride := (pointMul width (pt (rectangleDx width r) 0) 8).x
  return ⟨⟨r, stride⟩, length, 0⟩

/-- Go 1.27.0 image/image.go:248. The tag denotes the standard RGBA model. -/
def rgba64ColorModel (_ : RGBAHeader) : String := "RGBA64"

/-- Go 1.27.0 image/image.go:250. -/
def rgba64Bounds (header : RGBAHeader) : Rectangle := header.bounds

/-- Go 1.27.0 image/image.go:272–274. Width applies at each arithmetic step. -/
def rgba64PixOffset (width : Nat) (header : RGBAHeader) (p : Point) : Int :=
  let displacement := pointSub width p header.bounds.lower
  let row := pointMul width (pt displacement.y 0) header.stride
  let column := pointMul width (pt displacement.x 0) 8
  (pointAdd width row column).x

private def outside64 (header : RGBAHeader) (p : Point) : Prop :=
  p.x < header.bounds.lower.x ∨ p.x ≥ header.bounds.upper.x ∨
    p.y < header.bounds.lower.y ∨ p.y ≥ header.bounds.upper.y

private instance (header : RGBAHeader) (p : Point) : Decidable (outside64 header p) :=
  inferInstanceAs (Decidable (_ ∨ _ ∨ _ ∨ _))

/-- Go 1.27.0 image/image.go:256–268. Read four big-endian channel pairs.
The backing list includes bytes past the slice length through capacity. -/
def rgba64RGBA64At (width : Nat) (header : RGBAHeader) (backing : List Nat)
    (p : Point) : Option RGBAChannels := do
  if outside64 header p then return ⟨0, 0, 0, 0⟩
  let i := rgba64PixOffset width header p
  let j := (pointAdd width (pt i 0) (pt 8 0)).x
  if i < 0 ∨ j < i ∨ j > (backing.length : Int) then none else
    let pair := fun k => 256 * backing[i.toNat + k]! + backing[i.toNat + k + 1]!
    return ⟨pair 0, pair 2, pair 4, pair 6⟩

/-- Go 1.27.0 image/image.go:252–254. -/
def rgba64At (width : Nat) (header : RGBAHeader) (backing : List Nat)
    (p : Point) : Option (String × RGBAChannels) :=
  (rgba64RGBA64At width header backing p).map fun c => ("RGBA64", c)

theorem newRGBA64_checked_length (width : Nat) (r : Rectangle)
    (failed : pixelBufferLength width 8 r = none) : newRGBA64 width r = none := by
  simp [newRGBA64, failed]

theorem rgba64Bounds_preserves (header : RGBAHeader) : rgba64Bounds header = header.bounds := rfl
theorem rgba64ColorModel_tag (header : RGBAHeader) : rgba64ColorModel header = "RGBA64" := rfl

theorem rgba64PixOffset_axes (width : Nat) (header : RGBAHeader) (p : Point) :
    rgba64PixOffset width header p =
      (pointAdd width
        (pointMul width (pt (pointSub width p header.bounds.lower).y 0) header.stride)
        (pointMul width (pt (pointSub width p header.bounds.lower).x 0) 8)).x := rfl

theorem rgba64RGBA64At_left (width : Nat) (header : RGBAHeader) (backing : List Nat) (p : Point)
    (left : p.x < header.bounds.lower.x) :
    rgba64RGBA64At width header backing p = some ⟨0, 0, 0, 0⟩ := by
  simp [rgba64RGBA64At, outside64, left]

theorem rgba64At_wraps (width : Nat) (header : RGBAHeader) (backing : List Nat)
    (p : Point) (c : RGBAChannels) (source : rgba64RGBA64At width header backing p = some c) :
    rgba64At width header backing p = some ("RGBA64", c) := by
  simp [rgba64At, source]

end GoLean.Image
