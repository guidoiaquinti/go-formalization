namespace GoLean.Image.Gif

/-- Go 1.27.0, src/image/gif/writer.go:27–32. -/
def log2 (x : Int) : Nat := if x < 2 then 0 else (x - 1).toNat.log2

inductive PaletteColor where
  | rgba (r g b : Nat)
  | channels (r g b : Nat)
  | missing

private def rgb : PaletteColor → Option (List Nat)
  | .rgba r g b => some [r, g, b]
  | .channels r g b => some [r / 256, g / 256, b / 256]
  | .missing => none

private def encode (dst : List Nat) (palette : List PaletteColor) (remaining : Nat) :
    String × List Nat :=
  match palette with
  | [] => ("ok", List.replicate (3 * remaining) 0 ++ dst.drop (3 * remaining))
  | color :: rest =>
    match rgb color with
    | none => ("nil", dst)
    | some bytes =>
      let (status, tail) := encode (dst.drop 3) rest (remaining - 1)
      (status, bytes ++ tail)

/-- Go 1.27.0, src/image/gif/writer.go:191–218.
The destination has space for both the palette and the padded table. -/
def encodeColorTable (dst : List Nat) (palette : List PaletteColor) (size : Int) :
    String × Nat × List Nat :=
  if size < 0 || size ≥ 8 then ("size", 0, dst)
  else
    let entries := 2 ^ (size.toNat + 1)
    let (status, bytes) := encode dst palette entries
    (status, if status == "ok" then 3 * entries else 0, bytes)

/-- Go 1.27.0, src/image/gif/writer.go:220–228.
The length and transparent index, if present, are within both tables. -/
def colorTablesMatch (globalTable localTable : List Nat) (length : Nat)
    (transparent : Option Nat) : Bool :=
  let globalBytes := globalTable.take (3 * length)
  let localBytes := localTable.take (3 * length)
  match transparent with
  | none => globalBytes == localBytes
  | some index =>
    let offset := 3 * index
    globalBytes.take offset == localBytes.take offset &&
      globalBytes.drop (offset + 3) == localBytes.drop (offset + 3)

theorem log2_small (input : Int) (small : input < 2) : log2 input = 0 := by
  simp [log2, small]

theorem encodeColorTable_tooLarge (dst : List Nat) (palette : List PaletteColor) (size : Int)
    (large : 8 ≤ size) : encodeColorTable dst palette size = ("size", 0, dst) := by
  simp [encodeColorTable, large]

theorem colorTablesMatch_reflexive (bytes : List Nat) (length : Nat) (transparent : Option Nat) :
    colorTablesMatch bytes bytes length transparent = true := by
  cases transparent <;> simp [colorTablesMatch]

end GoLean.Image.Gif
