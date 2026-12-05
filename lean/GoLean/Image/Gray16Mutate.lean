import GoLean.Image.Alpha16Mutate
import GoLean.Image.Color.Gray16Model

namespace GoLean.Image

private def outsideGray16 (h : RGBAHeader) (p : Point) : Bool :=
  decide (p.x < h.bounds.lower.x ∨ p.x ≥ h.bounds.upper.x ∨
    p.y < h.bounds.lower.y ∨ p.y ≥ h.bounds.upper.y)

/-- Go 1.27.0 image/image.go:1000–1007. The two-byte layout shares the Alpha16 write rule. -/
def gray16SetGray16 (width : Nat) (h : RGBAHeader) (p : Point) (length : Int)
    (bytes : List Nat) (gray : Nat) : RGBAWriteStatus × List Nat :=
  alpha16SetAlpha16 width h p length bytes gray

/-- Go 1.27.0 image/image.go:979–987. Conversion occurs before the index assignment. -/
def gray16Set (width : Nat) (h : RGBAHeader) (p : Point) (length : Int)
    (bytes : List Nat) (input : Color.GrayInput) : Nat × (RGBAWriteStatus × List Nat) :=
  if outsideGray16 h p then (0, .ok, bytes)
  else
    let (converted, calls) := Color.gray16Model input
    match converted with
    | none => (calls, .callback, bytes)
    | some gray => (calls, gray16SetGray16 width h p length bytes gray)

/-- Go 1.27.0 image/image.go:989–998. Channels denote uint16 values.
The weighted sum with its rounding constant fits uint32 in this domain. -/
def gray16SetRGBA64 (width : Nat) (h : RGBAHeader) (p : Point) (length : Int)
    (bytes : List Nat) (r g b : Nat) : RGBAWriteStatus × List Nat :=
  let gray := (19595 * r + 38470 * g + 7471 * b + 32768) / 65536
  gray16SetGray16 width h p length bytes gray

/-- Go 1.27.0 image/image.go:1011–1025. Uses two-byte offsets. -/
def gray16SubImage (width : Nat) (h : RGBAHeader) (length : Int) (r : Rectangle) :
    Option RGBASubview :=
  alpha16SubImage width h length r

/-- Go 1.27.0 image/image.go:1028–1030. Does not read the receiver. -/
def gray16Opaque (_ : Option RGBAHeader) : Bool := true

theorem gray16Set_outside (width : Nat) (h : RGBAHeader) (p : Point) (length : Int)
    (bytes : List Nat) (input : Color.GrayInput) (left : p.x < h.bounds.lower.x) :
    gray16Set width h p length bytes input = (0, .ok, bytes) := by
  simp [gray16Set, outsideGray16, left]

theorem gray16SetGray16_outside (width : Nat) (h : RGBAHeader) (p : Point) (length : Int)
    (bytes : List Nat) (gray : Nat) (left : p.x < h.bounds.lower.x) :
    gray16SetGray16 width h p length bytes gray = (.ok, bytes) :=
  alpha16SetAlpha16_outside width h p length bytes gray left

theorem gray16SetRGBA64_formula (width : Nat) (h : RGBAHeader) (p : Point) (length : Int)
    (bytes : List Nat) (r g b : Nat) :
    gray16SetRGBA64 width h p length bytes r g b =
      gray16SetGray16 width h p length bytes ((19595 * r + 38470 * g + 7471 * b + 32768) / 65536) := rfl

theorem gray16SubImage_empty (width : Nat) (h : RGBAHeader) (length : Int) (r : Rectangle)
    (empty : rectangleEmpty (rectangleIntersect r h.bounds) = true) :
    gray16SubImage width h length r = some ⟨rectangleIntersect r h.bounds, 0, none⟩ :=
  alpha16SubImage_empty width h length r empty

theorem gray16Opaque_true (h : Option RGBAHeader) : gray16Opaque h = true := rfl

end GoLean.Image
