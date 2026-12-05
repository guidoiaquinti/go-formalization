import GoLean.Image.RGBAMutate
import GoLean.Image.Color.NRGBAModel

namespace GoLean.Image

private def outsideNRGBA (h : RGBAHeader) (p : Point) : Bool :=
  decide (p.x < h.bounds.lower.x ∨ p.x ≥ h.bounds.upper.x ∨
    p.y < h.bounds.lower.y ∨ p.y ≥ h.bounds.upper.y)

/-- Go 1.27.0 image/image.go:424–435. Direct copy into four-byte storage. -/
def nrgbaSetNRGBA (width : Nat) (h : RGBAHeader) (p : Point) (bytes channels : List Nat) :
    RGBAWriteStatus × List Nat :=
  rgbaSetRGBA width h p bytes channels

/-- Go 1.27.0 image/image.go:393–404. Conversion can fail before the byte
range is checked, and it is skipped entirely for points outside the bounds. -/
def nrgbaSet (width : Nat) (h : RGBAHeader) (p : Point) (bytes : List Nat)
    (input : Color.RGBAInput) : Nat × (RGBAWriteStatus × List Nat) :=
  if outsideNRGBA h p then (0, .ok, bytes)
  else
    let (converted, calls) := Color.nrgbaModel input
    match converted with
    | none => (calls, .callback, bytes)
    | some (r, g, b, a) => (calls, nrgbaSetNRGBA width h p bytes [r, g, b, a])

/-- Go 1.27.0 image/image.go:406–422. Intermediate alpha unpremultiplies RGB.
Zero alpha and full alpha both skip division. The channels denote uint16 values. -/
def nrgbaSetRGBA64 (width : Nat) (h : RGBAHeader) (p : Point) (bytes : List Nat)
    (r g b a : Nat) : RGBAWriteStatus × List Nat :=
  let narrow := fun x => x / 256 % 256
  let scale := fun x => if a = 0 ∨ a = 65535 then x else x * 65535 / a
  nrgbaSetNRGBA width h p bytes [narrow (scale r), narrow (scale g), narrow (scale b), narrow a]

/-- Go 1.27.0 image/image.go:438–452. Shares the four-byte RGBA slicing rule. -/
def nrgbaSubImage (width : Nat) (h : RGBAHeader) (length : Int) (r : Rectangle) :
    Option RGBASubview :=
  rgbaSubImage width h length r

/-- Go 1.27.0 image/image.go:455–470. Alpha is at the same offset as in RGBA. -/
def nrgbaOpaque (width : Nat) (h : RGBAHeader) (bytes : List Nat) : Option Bool :=
  rgbaOpaque width h bytes

theorem nrgbaSet_outside (width : Nat) (h : RGBAHeader) (p : Point) (bytes : List Nat)
    (input : Color.RGBAInput) (left : p.x < h.bounds.lower.x) :
    nrgbaSet width h p bytes input = (0, .ok, bytes) := by
  simp [nrgbaSet, outsideNRGBA, left]

theorem nrgbaSetNRGBA_outside (width : Nat) (h : RGBAHeader) (p : Point) (bytes c : List Nat)
    (left : p.x < h.bounds.lower.x) : nrgbaSetNRGBA width h p bytes c = (.ok, bytes) :=
  rgbaSetRGBA_outside width h p bytes c left

theorem nrgbaSetRGBA64_zero (width : Nat) (h : RGBAHeader) (p : Point) (bytes : List Nat)
    (r g b : Nat) : nrgbaSetRGBA64 width h p bytes r g b 0 =
      nrgbaSetNRGBA width h p bytes [r / 256 % 256, g / 256 % 256, b / 256 % 256, 0] := by
  simp [nrgbaSetRGBA64]

theorem nrgbaSubImage_empty (width : Nat) (h : RGBAHeader) (length : Int) (r : Rectangle)
    (empty : rectangleEmpty (rectangleIntersect r h.bounds) = true) :
    nrgbaSubImage width h length r = some ⟨rectangleIntersect r h.bounds, 0, none⟩ :=
  rgbaSubImage_empty width h length r empty

theorem nrgbaOpaque_empty (width : Nat) (h : RGBAHeader) (bytes : List Nat)
    (empty : rectangleEmpty h.bounds = true) : nrgbaOpaque width h bytes = some true :=
  rgbaOpaque_empty width h bytes empty

end GoLean.Image
