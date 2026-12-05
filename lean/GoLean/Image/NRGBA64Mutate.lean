import GoLean.Image.RGBA64Mutate
import GoLean.Image.Color.NRGBAModel

namespace GoLean.Image

private def outsideNRGBA64 (h : RGBAHeader) (p : Point) : Bool :=
  decide (p.x < h.bounds.lower.x ∨ p.x ≥ h.bounds.upper.x ∨
    p.y < h.bounds.lower.y ∨ p.y ≥ h.bounds.upper.y)

/-- Go 1.27.0 image/image.go:564–579. Direct copy into eight-byte storage. -/
def nrgba64SetNRGBA64 (width : Nat) (h : RGBAHeader) (p : Point) (bytes channels : List Nat) :
    RGBAWriteStatus × List Nat :=
  rgba64SetRGBA64 width h p bytes channels

/-- Go 1.27.0 image/image.go:525–539. Conversion can fail before the byte
range is checked, and it is skipped entirely for points outside the bounds. -/
def nrgba64Set (width : Nat) (h : RGBAHeader) (p : Point) (bytes : List Nat)
    (input : Color.RGBAInput) : Nat × (RGBAWriteStatus × List Nat) :=
  if outsideNRGBA64 h p then (0, .ok, bytes)
  else
    let (converted, calls) := Color.nrgba64Model input
    match converted with
    | none => (calls, .callback, bytes)
    | some (r, g, b, a) => (calls, nrgba64SetNRGBA64 width h p bytes [r, g, b, a])

/-- Go 1.27.0 image/image.go:542–561. Intermediate alpha unpremultiplies RGB.
Zero alpha and full alpha both skip division. The channels denote uint16 values. -/
def nrgba64SetRGBA64 (width : Nat) (h : RGBAHeader) (p : Point) (bytes : List Nat)
    (r g b a : Nat) : RGBAWriteStatus × List Nat :=
  let narrow := fun x => x % 65536
  let scale := fun x => if a = 0 ∨ a = 65535 then x else x * 65535 / a
  nrgba64SetNRGBA64 width h p bytes [narrow (scale r), narrow (scale g), narrow (scale b), narrow a]

/-- Go 1.27.0 image/image.go:582–596. Shares the eight-byte RGBA slicing rule. -/
def nrgba64SubImage (width : Nat) (h : RGBAHeader) (length : Int) (r : Rectangle) :
    Option RGBASubview :=
  rgba64SubImage width h length r

/-- Go 1.27.0 image/image.go:599–614. Alpha is at the same offset as in RGBA. -/
def nrgba64Opaque (width : Nat) (h : RGBAHeader) (bytes : List Nat) : Option Bool :=
  rgba64Opaque width h bytes

theorem nrgba64Set_outside (width : Nat) (h : RGBAHeader) (p : Point) (bytes : List Nat)
    (input : Color.RGBAInput) (left : p.x < h.bounds.lower.x) :
    nrgba64Set width h p bytes input = (0, .ok, bytes) := by
  simp [nrgba64Set, outsideNRGBA64, left]

theorem nrgba64SetNRGBA64_outside (width : Nat) (h : RGBAHeader) (p : Point) (bytes c : List Nat)
    (left : p.x < h.bounds.lower.x) : nrgba64SetNRGBA64 width h p bytes c = (.ok, bytes) :=
  rgba64SetRGBA64_outside width h p bytes c left

theorem nrgba64SetRGBA64_zero (width : Nat) (h : RGBAHeader) (p : Point) (bytes : List Nat)
    (r g b : Nat) : nrgba64SetRGBA64 width h p bytes r g b 0 =
      nrgba64SetNRGBA64 width h p bytes [r % 65536, g % 65536, b % 65536, 0] := by
  simp [nrgba64SetRGBA64]

theorem nrgba64SubImage_empty (width : Nat) (h : RGBAHeader) (length : Int) (r : Rectangle)
    (empty : rectangleEmpty (rectangleIntersect r h.bounds) = true) :
    nrgba64SubImage width h length r = some ⟨rectangleIntersect r h.bounds, 0, none⟩ :=
  rgba64SubImage_empty width h length r empty

theorem nrgba64Opaque_empty (width : Nat) (h : RGBAHeader) (bytes : List Nat)
    (empty : rectangleEmpty h.bounds = true) : nrgba64Opaque width h bytes = some true :=
  rgba64Opaque_empty width h bytes empty

end GoLean.Image
