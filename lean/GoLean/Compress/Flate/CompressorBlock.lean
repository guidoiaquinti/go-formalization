import GoLean.Compress.Flate.BlockWriter

namespace GoLean.Compress.Flate

-- https://github.com/golang/go/blob/go1.27.0/src/compress/flate/deflate.go#L160-L174
-- Valid window slices are assumed when blockStart ≤ index and a write occurs.
def compressorWriteBlock (writer : BlockWriter.State) (tokens : TokenState)
    (window : BlockWriter.Bytes) (blockStart index : Int) (eof sync fused : Bool) :
    Int × Nat × BlockWriter.State × TokenState :=
  if index > 0 || eof then
    let input := if blockStart ≤ index then
      some (window.extract blockStart.toNat index.toNat)
    else none
    let (writer, tokens) := BlockWriter.writeBlockDynamic writer tokens eof input sync fused
    (index, writer.core.error, writer, tokens)
  else
    (blockStart, 0, writer, tokens)

theorem compressorWriteBlock_skips (writer : BlockWriter.State) (tokens : TokenState)
    (window : BlockWriter.Bytes) (start index : Int) (sync fused : Bool)
    (h : index ≤ 0) :
    compressorWriteBlock writer tokens window start index false sync fused =
      (start, 0, writer, tokens) := by
  simp [compressorWriteBlock, Int.not_lt.mpr h]

theorem compressorWriteBlock_advances (writer : BlockWriter.State) (tokens : TokenState)
    (window : BlockWriter.Bytes) (start index : Int) (eof sync fused : Bool)
    (h : index > 0 ∨ eof = true) :
    (compressorWriteBlock writer tokens window start index eof sync fused).1 = index := by
  rcases h with h | rfl <;> simp [compressorWriteBlock, *]

-- https://github.com/golang/go/blob/go1.27.0/src/compress/flate/deflate.go#L175-L198
def compressorWriteBlockSkip (writer : BlockWriter.State) (tokens : TokenState)
    (window : BlockWriter.Bytes) (blockStart index : Int) (eof sync fused : Bool) :
    Int × Nat × BlockWriter.State × TokenState :=
  if index > 0 || eof then
    let (writer, tokens) :=
      if blockStart ≤ index then
        let input := window.extract blockStart.toNat index.toNat
        if tokens.n.toNat > input.size - (input.size >>> 6) then
          (BlockWriter.writeBlockHuff writer eof (some input) sync, tokens)
        else
          BlockWriter.writeBlockDynamic writer tokens eof (some input) sync fused
      else
        BlockWriter.writeBlock writer tokens eof none
    (index, writer.core.error, writer, tokens)
  else
    (blockStart, 0, writer, tokens)

theorem compressorWriteBlockSkip_skips (writer : BlockWriter.State) (tokens : TokenState)
    (window : BlockWriter.Bytes) (start index : Int) (sync fused : Bool) (h : index ≤ 0) :
    compressorWriteBlockSkip writer tokens window start index false sync fused =
      (start, 0, writer, tokens) := by
  simp [compressorWriteBlockSkip, Int.not_lt.mpr h]

theorem compressorWriteBlockSkip_advances (writer : BlockWriter.State) (tokens : TokenState)
    (window : BlockWriter.Bytes) (start index : Int) (eof sync fused : Bool)
    (h : index > 0 ∨ eof = true) :
    (compressorWriteBlockSkip writer tokens window start index eof sync fused).1 = index := by
  rcases h with h | rfl <;> simp [compressorWriteBlockSkip, *]

end GoLean.Compress.Flate
