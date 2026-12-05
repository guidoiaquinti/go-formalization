import GoLean.Image.RGBAMutate
import GoLean.Image.Color.CMYKModel

namespace GoLean.Image

private def outsideCMYK (h : RGBAHeader) (p : Point) : Bool :=
  decide (p.x < h.bounds.lower.x ∨ p.x ≥ h.bounds.upper.x ∨
    p.y < h.bounds.lower.y ∨ p.y ≥ h.bounds.upper.y)

/-- Go 1.27.0 image/image.go:1106–1117. Direct copy into four-byte storage. -/
def cmykSetCMYK (width : Nat) (h : RGBAHeader) (p : Point) (bytes channels : List Nat) :
    RGBAWriteStatus × List Nat :=
  rgbaSetRGBA width h p bytes channels

/-- Go 1.27.0 image/image.go:1080–1091. Conversion can fail before the byte
range is checked, and it is skipped entirely for points outside the bounds. -/
def cmykSet (width : Nat) (h : RGBAHeader) (p : Point) (bytes : List Nat)
    (input : Color.CMYKInput) : Nat × (RGBAWriteStatus × List Nat) :=
  if outsideCMYK h p then (0, .ok, bytes)
  else
    let (converted, calls) := Color.cmykModel input
    match converted with
    | none => (calls, .callback, bytes)
    | some (c, m, y, k) => (calls, cmykSetCMYK width h p bytes [c.toNat, m.toNat, y.toNat, k.toNat])

/-- Go 1.27.0 image/image.go:1093–1104. Converts high RGB bytes, ignoring alpha. -/
def cmykSetRGBA64 (width : Nat) (h : RGBAHeader) (p : Point) (bytes : List Nat)
    (r g b : Nat) : RGBAWriteStatus × List Nat :=
  let high := fun x => BitVec.ofNat 8 (x / 256)
  let (c, m, y, k) := Color.rgbToCMYK (high r) (high g) (high b)
  cmykSetCMYK width h p bytes [c.toNat, m.toNat, y.toNat, k.toNat]

/-- Go 1.27.0 image/image.go:1120–1134. Shares the four-byte RGBA slicing rule. -/
def cmykSubImage (width : Nat) (h : RGBAHeader) (length : Int) (r : Rectangle) :
    Option RGBASubview :=
  rgbaSubImage width h length r

/-- Go 1.27.0 image/image.go:1137–1139. Does not read the receiver. -/
def cmykOpaque (_ : Option RGBAHeader) : Bool := true

theorem cmykSet_outside (width : Nat) (h : RGBAHeader) (p : Point) (bytes : List Nat)
    (input : Color.CMYKInput) (left : p.x < h.bounds.lower.x) :
    cmykSet width h p bytes input = (0, .ok, bytes) := by
  simp [cmykSet, outsideCMYK, left]

theorem cmykSetCMYK_outside (width : Nat) (h : RGBAHeader) (p : Point) (bytes c : List Nat)
    (left : p.x < h.bounds.lower.x) : cmykSetCMYK width h p bytes c = (.ok, bytes) :=
  rgbaSetRGBA_outside width h p bytes c left

theorem cmykSetRGBA64_converts (width : Nat) (h : RGBAHeader) (p : Point) (bytes : List Nat)
    (r g b : Nat) :
    let (c, m, y, k) := Color.rgbToCMYK (BitVec.ofNat 8 (r / 256))
      (BitVec.ofNat 8 (g / 256)) (BitVec.ofNat 8 (b / 256))
    cmykSetRGBA64 width h p bytes r g b =
      cmykSetCMYK width h p bytes [c.toNat, m.toNat, y.toNat, k.toNat] := rfl

theorem cmykSubImage_empty (width : Nat) (h : RGBAHeader) (length : Int) (r : Rectangle)
    (empty : rectangleEmpty (rectangleIntersect r h.bounds) = true) :
    cmykSubImage width h length r = some ⟨rectangleIntersect r h.bounds, 0, none⟩ :=
  rgbaSubImage_empty width h length r empty

theorem cmykOpaque_true (h : Option RGBAHeader) : cmykOpaque h = true := rfl

end GoLean.Image
