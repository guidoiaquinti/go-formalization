import GoLean.Compress.Flate.CodegenHeader
import GoLean.Compress.Flate.FixedHuffman

namespace GoLean.Compress.Flate.BlockSize

private def lengthExtra : List Nat :=
  [0,0,0,0,0,0,0,0,1,1,1,1,2,2,2,2,3,3,3,3,4,4,4,4,5,5,5,5,0]

private def offsetExtra : List Nat :=
  [0,0,0,0,1,1,2,2,3,3,4,4,5,5,6,6,7,7,8,8,9,9,10,10,11,11,12,12,13,13]

structure Histogram where
  literal : List (BitVec 16)
  offset : List (BitVec 16)
  codegen : List (BitVec 16)

structure Encoders where
  literal : List HCode
  offset : List HCode
  codegen : List HCode

private def score (codes : List HCode) (frequencies : List (BitVec 16)) : Nat :=
  match bitLength 64 (some codes) frequencies with
  | .value n => n
  | _ => 0

private def weighted (frequencies : List (BitVec 16)) (extra : List Nat) : Nat :=
  (frequencies.zip extra).foldl (fun cost (frequency, bits) => cost + frequency.toNat * bits) 0

/-- Go 1.27.0 compress/flate/huffman_bit_writer.go:388–393. -/
def dynamicReuseSize (width : Nat) (h : Histogram) (e : Encoders) : BitVec width :=
  BitVec.ofNat width (score e.literal h.literal + score e.offset h.offset)

/-- Go 1.27.0 compress/flate/huffman_bit_writer.go:395–404. -/
def dynamicSize (h : Histogram) (e : Encoders) (extra : BitVec width) : BitVec width × Nat :=
  let (cost, count) := headerSize h.codegen e.codegen
  let header := match cost with
    | .value n => n
    | _ => 0
  (BitVec.ofNat width header + dynamicReuseSize width h e + extra, count)

/-- Go 1.27.0 compress/flate/huffman_bit_writer.go:43–67 and 406–416.
The low-five-bit masks leave the in-range array indices unchanged. -/
def extraBitSize (width : Nat) (h : Histogram) : BitVec width :=
  BitVec.ofNat width (weighted (h.literal.drop 257) lengthExtra + weighted h.offset offsetExtra)

/-- Go 1.27.0 compress/flate/huffman_bit_writer.go:418–424. -/
def fixedSize (h : Histogram) (extra : BitVec width) : BitVec width :=
  BitVec.ofNat width (3 + score generateFixedLiteralEncoding.codes h.literal +
    score generateFixedOffsetEncoding.codes h.offset) + extra

private def emptyHistogram : Histogram :=
  ⟨List.replicate 286 0, List.replicate 30 0, List.replicate 19 0⟩

set_option maxRecDepth 8192 in
theorem dynamicReuseSize_empty (width : Nat) (codes : Encoders) :
    dynamicReuseSize width emptyHistogram codes = 0 := rfl

theorem dynamicSize_empty (codes : Encoders) (extra : BitVec width) :
    dynamicSize emptyHistogram codes extra = ((29 : BitVec width) + extra, 4) := by
  unfold dynamicSize
  have header : headerSize emptyHistogram.codegen codes.codegen = (.value 29, 4) :=
    headerSize_emptyHistogram codes.codegen
  rw [header, dynamicReuseSize_empty]
  simp

theorem extraBitSize_lastDistance :
    extraBitSize 64 { emptyHistogram with offset := List.replicate 29 0 ++ [1] } = 13 := rfl

set_option maxRecDepth 8192 in
theorem fixedSize_empty (extra : BitVec width) :
    fixedSize emptyHistogram extra = (3 : BitVec width) + extra := rfl

end GoLean.Compress.Flate.BlockSize
