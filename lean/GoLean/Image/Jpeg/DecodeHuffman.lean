import GoLean.Image.Jpeg.HuffmanTables
import GoLean.Image.Jpeg.UnreadStuffed

namespace GoLean.Image.Jpeg

inductive HuffmanError where
  | uninitialized | badCode | input (cause : ByteError)

private def rewind (s : HuffmanBits) : HuffmanBits :=
  if s.input.unreadable == 0 then s
  else
    let restored := unreadByteStuffedByte
      ⟨s.input.cursor,s.input.unreadable,s.accumulator,s.count,s.mask⟩
    ⟨{ s.input with cursor := restored.cursor, unreadable := 0 },
      restored.accumulator,restored.count,restored.mask⟩

private def slowDecode (h : DecoderHuffman) (s : HuffmanBits) (code : Int) :
    Nat → Except HuffmanError Nat × HuffmanBits
  | 0 => (.error .badCode,s)
  | fuel + 1 =>
    let (bit,next) := decodeBit s
    match bit with
    | .error e => (.error (.input e),next)
    | .ok bit =>
      let code := code + if bit then 1 else 0
      let (low,high,index) := h.ranges[15-fuel]!
      if code ≤ high then (.ok h.values[(index+code-low).toNat]!,next)
      else slowDecode h next (code*2) fuel

/-- Go 1.27.0 image/jpeg/huffman.go:195–239.
The lookup and ranges come from initialized canonical tables. -/
def decodeHuffman (h : DecoderHuffman) (s : HuffmanBits) :
    Except HuffmanError Nat × HuffmanBits :=
  if h.size == 0 then (.error .uninitialized,s)
  else
    let (err,next) := if s.count < 8 then ensureNBits s 8 else (none,s)
    match err with
    | some .shortInput | some .missingStuffing => slowDecode h (rewind next) 0 16
    | some e => (.error (.input e),next)
    | none =>
      let key := (next.accumulator >>> (next.count-8).toUInt32).toNat % 256
      let word := h.lookup[key]!
      if word == 0 then slowDecode h next 0 16
      else
        let n := word % 256 - 1
        (.ok (word / 256), { next with count := next.count-n, mask := next.mask >>> n.toUInt32 })

theorem decodeHuffman_uninitialized (h : DecoderHuffman) (s : HuffmanBits) (empty : h.size = 0) :
    decodeHuffman h s = (.error .uninitialized,s) := by simp [decodeHuffman, empty]

end GoLean.Image.Jpeg
