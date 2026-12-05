import GoLean.Compress.Bzip2.BitReader

namespace GoLean.Compress.Bzip2

structure BlockHeaderResult where
  wantCRC : Nat
  blockCRC : Nat
  fileCRC : Nat
  detail : String

private def countSymbols (bitmap : Nat) (br : BitReader) : Nat × BitReader :=
  (List.range 16).foldl (fun (total, br) i =>
    if bitmap.testBit (15 - i) then
      let (group, next) := bitReaderReadBits64 br 16
      let found := (List.range 16).countP (fun bit => group.toNat.testBit bit)
      (total + found, next)
    else (total, br)) (0, br)

private def unary (br : BitReader) : Nat → Nat × BitReader
  | 0 => (0, br)
  | fuel + 1 =>
    let (bit, next) := bitReaderReadBits64 br 1
    if bit == 0 then (0, next)
    else
      let (count, final) := unary next fuel
      (count + 1, final)

private def firstBadSelector (trees count : Nat) (br : BitReader) : Bool × BitReader :=
  (List.range count).foldl (fun (bad, br) _ =>
    if bad then (true, br)
    else
      let (index, next) := unary br (br.input.length * 8 + br.pending + 1)
      (index ≥ trees, next)) (false, br)

/-- Go 1.27.0, src/compress/bzip2/bzip2.go:236–319.
Models the prelude through selector validation and the initial code-length
check. Valid code lengths delegate the remainder of block decoding. -/
def readBlock (initial : BitVec 32) (br : BitReader) : BlockHeaderResult :=
  let (checksum, br) := bitReaderReadBits64 br 32
  let want := BitVec.ofNat 32 checksum.toNat
  let updated := ((initial <<< 1) ||| (initial >>> 31)) ^^^ want
  let (randomized, br) := bitReaderReadBits64 br 1
  let detail :=
    if randomized != 0 then "deprecated randomized files"
    else
      let (_, br) := bitReaderReadBits64 br 24
      let (bitmap, br) := bitReaderReadBits64 br 16
      let (symbols, br) := countSymbols bitmap.toNat br
      if symbols == 0 then "no symbols in input"
      else
        let (trees, br) := bitReaderReadBits64 br 3
        if trees.toNat < 2 || trees.toNat > 6 then "invalid number of Huffman trees"
        else
          let (selectors, br) := bitReaderReadBits64 br 15
          let (bad, br) := firstBadSelector trees.toNat selectors.toNat br
          if bad then "tree index too large"
          else
            let (length, _) := bitReaderReadBits64 br 5
            if length.toNat < 1 || length.toNat > 20 then "Huffman length out of range"
            else "delegated"
  ⟨want.toNat, 0, updated.toNat, detail⟩

theorem readBlock_resetsCRC (initial : BitVec 32) (br : BitReader) :
    (readBlock initial br).blockCRC = 0 := rfl

end GoLean.Compress.Bzip2
