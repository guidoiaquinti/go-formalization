import GoLean.Image.BufferLength
import GoLean.Image.RGBAAccess
import GoLean.Image.Color.YCbCr

namespace GoLean.Image

/-- Go 1.27.0 image/ycbcr.go:23–40. Unknown ratios have a fixed label. -/
def yCbCrRatioString : Int → String
  | 0 => "YCbCrSubsampleRatio444"
  | 1 => "YCbCrSubsampleRatio422"
  | 2 => "YCbCrSubsampleRatio420"
  | 3 => "YCbCrSubsampleRatio440"
  | 4 => "YCbCrSubsampleRatio411"
  | 5 => "YCbCrSubsampleRatio410"
  | _ => "YCbCrSubsampleRatioUnknown"

private def factors : Int → Int × Int
  | 1 => (2, 1)
  | 2 => (2, 2)
  | 3 => (1, 2)
  | 4 => (4, 1)
  | 5 => (4, 2)
  | _ => (1, 1)

structure YCbCrHeader where
  bounds : Rectangle
  ratio : Int
  yStride : Int
  cStride : Int

private def sum (width : Nat) (x y : Int) : Int :=
  (pointAdd width (pt x 0) (pt y 0)).x

private def difference (width : Nat) (x y : Int) : Int :=
  (pointSub width (pt x 0) (pt y 0)).x

private def product (width : Nat) (x y : Int) : Int :=
  (pointMul width (pt x 0) y).x

/-- Go 1.27.0 image/ycbcr.go:147–171. Preserves native-width arithmetic and
Go's quotient towards zero for negative endpoints. -/
def yCbCrSize (width : Nat) (r : Rectangle) (ratio : Int) : Int × Int × Int × Int :=
  let axis := fun lo hi factor =>
    difference width ((sum width hi (factor - 1)).tdiv factor) (lo.tdiv factor)
  let (horizontal, vertical) := factors ratio
  (rectangleDx width r, rectangleDy width r,
    axis r.lower.x r.upper.x horizontal, axis r.lower.y r.upper.y vertical)

structure YCbCrAllocation where
  header : YCbCrHeader
  yLength : Int
  cLength : Int

/-- Go 1.27.0 image/ycbcr.go:175–200. The planes are zeroed, and each
capacity equals its length. Resource allocation failures are outside scope. -/
def newYCbCr (width : Nat) (r : Rectangle) (ratio : Int) : Option YCbCrAllocation :=
  let (w, h, cw, ch) := yCbCrSize width r ratio
  let total := add2NonNeg width (mul3NonNeg width 1 w h) (mul3NonNeg width 2 cw ch)
  if total < 0 then none else
    let i0 := product width w h
    let i1 := sum width i0 (product width cw ch)
    return ⟨⟨r, ratio, w, cw⟩, i0, difference width i1 i0⟩

/-- Go 1.27.0 image/ycbcr.go:63–65. -/
def yCbCrColorModel (_ : YCbCrHeader) : String := "YCbCr"

/-- Go 1.27.0 image/ycbcr.go:67–69. -/
def yCbCrBounds (p : YCbCrHeader) : Rectangle := p.bounds

/-- Go 1.27.0 image/ycbcr.go:95–97. -/
def yCbCrYOffset (width : Nat) (h : YCbCrHeader) (p : Point) : Int :=
  alpha p.y p.x
where
  alpha y x := sum width (product width (difference width y h.bounds.lower.y) h.yStride)
    (difference width x h.bounds.lower.x)

/-- Go 1.27.0 image/ycbcr.go:101–115. Divides coordinates before subtraction. -/
def yCbCrCOffset (width : Nat) (h : YCbCrHeader) (p : Point) : Int :=
  let (sx, sy) := factors h.ratio
  sum width (product width (difference width (p.y.tdiv sy) (h.bounds.lower.y.tdiv sy)) h.cStride)
    (difference width (p.x.tdiv sx) (h.bounds.lower.x.tdiv sx))

private def getPlane (plane : List Nat) (i : Int) : Option Nat :=
  if i < 0 then none else plane[i.toNat]?

abbrev YCbCrPixel := Nat × Nat × Nat

/-- Go 1.27.0 image/ycbcr.go:80–91. Uses independently bounded planes. -/
def yCbCrYCbCrAt (width : Nat) (h : YCbCrHeader) (p : Point)
    (y cb cr : List Nat) : Option YCbCrPixel := do
  if p.x < h.bounds.lower.x ∨ p.x ≥ h.bounds.upper.x ∨
      p.y < h.bounds.lower.y ∨ p.y ≥ h.bounds.upper.y then
    return (0, 0, 0)
  let yi := yCbCrYOffset width h p
  let ci := yCbCrCOffset width h p
  return (← getPlane y yi, ← getPlane cb ci, ← getPlane cr ci)

/-- Go 1.27.0 image/ycbcr.go:71–73. Wraps a color.YCbCr. -/
def yCbCrAt (width : Nat) (h : YCbCrHeader) (p : Point) (y cb cr : List Nat) :
    Option (String × YCbCrPixel) :=
  (yCbCrYCbCrAt width h p y cb cr).map fun c => ("YCbCr", c)

/-- Go 1.27.0 image/ycbcr.go:75–78. -/
def yCbCrRGBA64At (width : Nat) (h : YCbCrHeader) (p : Point) (y cb cr : List Nat) :
    Option (Int × Int × Int × Int) :=
  (yCbCrYCbCrAt width h p y cb cr).map fun (a, b, c) =>
    Color.yCbCrRGBA (BitVec.ofNat 8 a) (BitVec.ofNat 8 b) (BitVec.ofNat 8 c)

theorem yCbCrRatioString_420 : yCbCrRatioString 2 = "YCbCrSubsampleRatio420" := rfl
theorem yCbCrSize_444 (width : Nat) (r : Rectangle) :
    yCbCrSize width r 0 = (rectangleDx width r, rectangleDy width r,
      difference width (sum width r.upper.x 0) r.lower.x,
      difference width (sum width r.upper.y 0) r.lower.y) := by
  simp [yCbCrSize, factors]

theorem newYCbCr_checked (width : Nat) (r : Rectangle) (ratio : Int)
    (failed : let (w, h, cw, ch) := yCbCrSize width r ratio
              add2NonNeg width (mul3NonNeg width 1 w h) (mul3NonNeg width 2 cw ch) < 0) :
    newYCbCr width r ratio = none := by
  generalize hs : yCbCrSize width r ratio = size at *
  obtain ⟨w, h, cw, ch⟩ := size
  simp [newYCbCr, hs, failed]

theorem yCbCrColorModel_tag (p : YCbCrHeader) : yCbCrColorModel p = "YCbCr" := rfl
theorem yCbCrBounds_preserves (p : YCbCrHeader) : yCbCrBounds p = p.bounds := rfl

theorem yCbCrYOffset_axes (width : Nat) (h : YCbCrHeader) (p : Point) :
    yCbCrYOffset width h p =
      sum width (product width (difference width p.y h.bounds.lower.y) h.yStride)
        (difference width p.x h.bounds.lower.x) := rfl

theorem yCbCrCOffset_420 (width : Nat) (h : YCbCrHeader) (p : Point)
    (ratio : h.ratio = 2) :
    yCbCrCOffset width h p =
      sum width (product width (difference width (p.y.tdiv 2) (h.bounds.lower.y.tdiv 2)) h.cStride)
        (difference width (p.x.tdiv 2) (h.bounds.lower.x.tdiv 2)) := by
  simp [yCbCrCOffset, ratio, factors]

theorem yCbCrYCbCrAt_left (width : Nat) (h : YCbCrHeader) (p : Point)
    (y cb cr : List Nat) (left : p.x < h.bounds.lower.x) :
    yCbCrYCbCrAt width h p y cb cr = some (0, 0, 0) := by
  simp [yCbCrYCbCrAt, left]

theorem yCbCrAt_wraps (width : Nat) (h : YCbCrHeader) (p : Point) (y cb cr : List Nat)
    (c : YCbCrPixel) (source : yCbCrYCbCrAt width h p y cb cr = some c) :
    yCbCrAt width h p y cb cr = some ("YCbCr", c) := by simp [yCbCrAt, source]

theorem yCbCrRGBA64At_converts (width : Nat) (h : YCbCrHeader) (p : Point)
    (y cb cr : List Nat) (a b c : Nat)
    (source : yCbCrYCbCrAt width h p y cb cr = some (a, b, c)) :
    yCbCrRGBA64At width h p y cb cr =
      some (Color.yCbCrRGBA (BitVec.ofNat 8 a) (BitVec.ofNat 8 b) (BitVec.ofNat 8 c)) := by
  simp [yCbCrRGBA64At, source]

end GoLean.Image
