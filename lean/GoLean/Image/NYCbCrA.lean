import GoLean.Image.YCbCrAccess
import GoLean.Image.RectangleRelations
import GoLean.Image.Color.NYCbCrA

namespace GoLean.Image

structure NYCbCrAHeader where
  yCbCr : YCbCrHeader
  aStride : Int

structure NYCbCrAAllocation where
  header : NYCbCrAHeader
  yLength : Int
  cLength : Int

/-- Go 1.27.0 image/ycbcr.go:299–327. A has the same length and stride as Y. -/
def newNYCbCrA (width : Nat) (r : Rectangle) (ratio : Int) : Option NYCbCrAAllocation :=
  let (w, h, cw, ch) := yCbCrSize width r ratio
  let total := add2NonNeg width (mul3NonNeg width 2 w h) (mul3NonNeg width 2 cw ch)
  if total < 0 then none
  else some ⟨⟨⟨r, ratio, w, cw⟩, w⟩, w * h, cw * ch⟩

/-- Go 1.27.0 image/ycbcr.go:211–213. -/
def nYCbCrAColorModel (_ : NYCbCrAHeader) : String := "NYCbCrA"

/-- Go 1.27.0 image/ycbcr.go:243–245. -/
def nYCbCrAAOffset (width : Nat) (h : NYCbCrAHeader) (p : Point) : Int :=
  yCbCrYOffset width { h.yCbCr with yStride := h.aStride } p

abbrev NYCbCrAPixel := Nat × Nat × Nat × Nat

/-- Go 1.27.0 image/ycbcr.go:224–239. All four indices must be valid in bounds. -/
def nYCbCrANYCbCrAAt (width : Nat) (h : NYCbCrAHeader) (p : Point)
    (y cb cr a : List Nat) : Option NYCbCrAPixel := do
  let r := h.yCbCr.bounds
  if p.x < r.lower.x ∨ p.x ≥ r.upper.x ∨ p.y < r.lower.y ∨ p.y ≥ r.upper.y then
    return (0, 0, 0, 0)
  let (yy, blue, red) ← yCbCrYCbCrAt width h.yCbCr p y cb cr
  let i := nYCbCrAAOffset width h p
  if i < 0 then none else
    return (yy, blue, red, ← a[i.toNat]?)

/-- Go 1.27.0 image/ycbcr.go:215–217. Wraps a color.NYCbCrA. -/
def nYCbCrAAt (width : Nat) (h : NYCbCrAHeader) (p : Point) (y cb cr a : List Nat) :
    Option (String × NYCbCrAPixel) :=
  (nYCbCrANYCbCrAAt width h p y cb cr a).map fun c => ("NYCbCrA", c)

/-- Go 1.27.0 image/ycbcr.go:219–222. -/
def nYCbCrARGBA64At (width : Nat) (h : NYCbCrAHeader) (p : Point) (y cb cr a : List Nat) :
    Option (Int × Int × Int × Int) :=
  (nYCbCrANYCbCrAAt width h p y cb cr a).map fun (aa, bb, cc, dd) =>
    Color.nYCbCrARGBA (BitVec.ofNat 8 aa) (BitVec.ofNat 8 bb) (BitVec.ofNat 8 cc) (BitVec.ofNat 8 dd)

structure PlaneSubview where
  bounds : Rectangle
  ratio : Int
  yStride : Int
  cStride : Int
  aStride : Int
  offsets : List Int

/-- Go 1.27.0 image/ycbcr.go:120–141. An empty view retains the ratio and
has no plane offsets. Successful nonempty views retain both strides. -/
def yCbCrSubImage (width : Nat) (h : YCbCrHeader) (clip : Rectangle)
    (yl bl rl : Int) : Option PlaneSubview :=
  let r := rectangleIntersect clip h.bounds
  if rectangleEmpty r then some ⟨r, h.ratio, 0, 0, 0, []⟩ else
    let yi := yCbCrYOffset width h r.lower
    let ci := yCbCrCOffset width h r.lower
    if yi < 0 ∨ yi > yl ∨ ci < 0 ∨ ci > bl ∨ ci > rl then none
    else some ⟨r, h.ratio, h.yStride, h.cStride, 0, [yi, ci, ci]⟩

/-- Go 1.27.0 image/ycbcr.go:249–277. Adds an independently offset alpha view. -/
def nYCbCrASubImage (width : Nat) (h : NYCbCrAHeader) (clip : Rectangle)
    (yl bl rl al : Int) : Option PlaneSubview := do
  let view ← yCbCrSubImage width h.yCbCr clip yl bl rl
  if view.offsets.isEmpty then return view
  let ai := nYCbCrAAOffset width h view.bounds.lower
  if ai < 0 ∨ ai > al then none else return { view with aStride := h.aStride, offsets := view.offsets ++ [ai] }

/-- Go 1.27.0 image/ycbcr.go:143–145. Does not read the receiver. -/
def yCbCrOpaque (_ : Option YCbCrHeader) : Bool := true

private def scanAlpha (width : Nat) (bytes : List Nat) (start stop stride : Int) :
    Nat → Option Bool
  | 0 => some true
  | rows + 1 =>
    if start < 0 ∨ stop < start ∨ stop > (bytes.length : Int) then none else
      if !((bytes.drop start.toNat).take (stop - start).toNat).all (· == 255) then some false
      else
        let advance := fun i => (pointAdd width (pt i 0) (pt stride 0)).x
        scanAlpha width bytes (advance start) (advance stop) stride rows

/-- Go 1.27.0 image/ycbcr.go:280–295. The alpha backing list includes spare capacity. -/
def nYCbCrAOpaque (width : Nat) (h : NYCbCrAHeader) (bytes : List Nat) : Option Bool :=
  let r := h.yCbCr.bounds
  if rectangleEmpty r then some true else
    scanAlpha width bytes 0 (rectangleDx width r) h.aStride (rectangleDy width r).toNat

theorem newNYCbCrA_checked (width : Nat) (r : Rectangle) (ratio : Int)
    (failed : let (w, h, cw, ch) := yCbCrSize width r ratio
              add2NonNeg width (mul3NonNeg width 2 w h) (mul3NonNeg width 2 cw ch) < 0) :
    newNYCbCrA width r ratio = none := by
  generalize hs : yCbCrSize width r ratio = size at *
  obtain ⟨w, h, cw, ch⟩ := size
  simp [newNYCbCrA, hs, failed]

theorem nYCbCrAColorModel_tag (h : NYCbCrAHeader) : nYCbCrAColorModel h = "NYCbCrA" := rfl
theorem nYCbCrAAOffset_stride (width : Nat) (h : NYCbCrAHeader) (p : Point) :
    nYCbCrAAOffset width h p = yCbCrYOffset width { h.yCbCr with yStride := h.aStride } p := rfl

theorem nYCbCrANYCbCrAAt_left (width : Nat) (h : NYCbCrAHeader) (p : Point)
    (y cb cr a : List Nat) (left : p.x < h.yCbCr.bounds.lower.x) :
    nYCbCrANYCbCrAAt width h p y cb cr a = some (0, 0, 0, 0) := by
  simp [nYCbCrANYCbCrAAt, left]

theorem nYCbCrAAt_wraps (width : Nat) (h : NYCbCrAHeader) (p : Point) (y cb cr a : List Nat)
    (c : NYCbCrAPixel) (source : nYCbCrANYCbCrAAt width h p y cb cr a = some c) :
    nYCbCrAAt width h p y cb cr a = some ("NYCbCrA", c) := by simp [nYCbCrAAt, source]

theorem nYCbCrARGBA64At_converts (width : Nat) (h : NYCbCrAHeader) (p : Point)
    (y cb cr a : List Nat) (l u v alpha : Nat)
    (source : nYCbCrANYCbCrAAt width h p y cb cr a = some (l, u, v, alpha)) :
    nYCbCrARGBA64At width h p y cb cr a =
      some (Color.nYCbCrARGBA (BitVec.ofNat 8 l) (BitVec.ofNat 8 u)
        (BitVec.ofNat 8 v) (BitVec.ofNat 8 alpha)) := by
  simp [nYCbCrARGBA64At, source]

theorem yCbCrSubImage_empty (width : Nat) (h : YCbCrHeader) (clip : Rectangle) (yl bl rl : Int)
    (empty : rectangleEmpty (rectangleIntersect clip h.bounds) = true) :
    yCbCrSubImage width h clip yl bl rl = some ⟨rectangleIntersect clip h.bounds, h.ratio, 0, 0, 0, []⟩ := by
  simp [yCbCrSubImage, empty]

theorem nYCbCrASubImage_empty (width : Nat) (h : NYCbCrAHeader) (clip : Rectangle) (yl bl rl al : Int)
    (empty : rectangleEmpty (rectangleIntersect clip h.yCbCr.bounds) = true) :
    nYCbCrASubImage width h clip yl bl rl al =
      some ⟨rectangleIntersect clip h.yCbCr.bounds, h.yCbCr.ratio, 0, 0, 0, []⟩ := by
  simp [nYCbCrASubImage, yCbCrSubImage_empty width h.yCbCr clip yl bl rl empty]

theorem yCbCrOpaque_true (h : Option YCbCrHeader) : yCbCrOpaque h = true := rfl

theorem nYCbCrAOpaque_empty (width : Nat) (h : NYCbCrAHeader) (bytes : List Nat)
    (empty : rectangleEmpty h.yCbCr.bounds = true) :
    nYCbCrAOpaque width h bytes = some true := by simp [nYCbCrAOpaque, empty]

end GoLean.Image
