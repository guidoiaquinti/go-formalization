import GoLean.Image.AlphaAccess

namespace GoLean.Image

inductive PaletteEntry where
  | nilColor
  | rgba64 (channels : RGBAChannels)
  | gray16 (gray : Nat)

structure PaletteView where
  entries : List PaletteEntry
  isNil : Bool

/-- Go 1.27.0 image/image.go:1282–1289. Preserves the supplied palette. -/
def newPaletted (width : Nat) (r : Rectangle) (palette : PaletteView) :
    Option (RGBAAllocation × PaletteView) :=
  (newAlpha width r).map fun allocation => (allocation, palette)

/-- Go 1.27.0 image/image.go:1163. The interface wraps the supplied palette. -/
def palettedColorModel (palette : PaletteView) : PaletteView := palette

/-- Go 1.27.0 image/image.go:1165. -/
def palettedBounds (header : RGBAHeader) : Rectangle := header.bounds

/-- Go 1.27.0 image/image.go:1200–1202. -/
def palettedPixOffset := alphaPixOffset

/-- Go 1.27.0 image/image.go:1220–1226. Returns zero outside and otherwise reads
the pixel array independently of the palette length. -/
def palettedColorIndexAt := alphaAlphaAt

/-- Go 1.27.0 image/image.go:1167–1176. Failure denotes an index panic. -/
def palettedAt (width : Nat) (h : RGBAHeader) (bytes : List Nat) (p : Point)
    (palette : PaletteView) : Option PaletteEntry := do
  if palette.entries.isEmpty then return .nilColor
  let i ← palettedColorIndexAt width h bytes p
  palette.entries[i]?

inductive PaletteRGBAResult where
  | channels (value : RGBAChannels)
  | indexPanic
  | nilPanic

/-- Go 1.27.0 image/image.go:1178–1196, with RGBA64 and Gray16 entries. -/
def palettedRGBA64At (width : Nat) (h : RGBAHeader) (bytes : List Nat) (p : Point)
    (palette : PaletteView) : PaletteRGBAResult :=
  if palette.entries.isEmpty then .channels ⟨0, 0, 0, 0⟩
  else match palettedAt width h bytes p palette with
    | none => .indexPanic
    | some .nilColor => .nilPanic
    | some (.rgba64 c) => .channels c
    | some (.gray16 y) => .channels ⟨y, y, y, 65535⟩

theorem newPaletted_preserves (width : Nat) (r : Rectangle) (palette : PaletteView) (a : RGBAAllocation)
    (allocated : newAlpha width r = some a) : newPaletted width r palette = some (a, palette) := by
  simp [newPaletted, allocated]

theorem palettedBounds_preserves (h : RGBAHeader) : palettedBounds h = h.bounds := rfl
theorem palettedColorModel_preserves (p : PaletteView) : palettedColorModel p = p := rfl

theorem palettedPixOffset_axes (width : Nat) (h : RGBAHeader) (p : Point) :
    palettedPixOffset width h p =
      (pointAdd width
        (pointMul width (pt (pointSub width p h.bounds.lower).y 0) h.stride)
        (pt (pointSub width p h.bounds.lower).x 0)).x := rfl

theorem palettedColorIndexAt_left (width : Nat) (h : RGBAHeader) (bytes : List Nat) (p : Point)
    (left : p.x < h.bounds.lower.x) :
    palettedColorIndexAt width h bytes p = some 0 :=
  alphaAlphaAt_left width h bytes p left

theorem palettedAt_empty (width : Nat) (h : RGBAHeader) (bytes : List Nat) (p : Point) (nil : Bool) :
    palettedAt width h bytes p ⟨[], nil⟩ = some .nilColor := rfl

theorem palettedRGBA64At_empty (width : Nat) (h : RGBAHeader) (bytes : List Nat)
    (p : Point) (nil : Bool) :
    palettedRGBA64At width h bytes p ⟨[], nil⟩ = .channels ⟨0, 0, 0, 0⟩ := rfl

end GoLean.Image
