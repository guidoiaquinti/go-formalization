import GoLean.Image.Jpeg.HuffmanBits
import GoLean.Image.Jpeg.UnreadStuffed

namespace GoLean.Image.Jpeg

/-- Go 1.27.0 image/jpeg/reader.go:256–303. Rewind Huffman lookahead
before a raw operation, even when the requested length is zero. -/
private def beginRaw (s : HuffmanBits) : HuffmanBits :=
  if s.input.unreadable != 0 && s.count >= 8 then
    let restored := unreadByteStuffedByte
      ⟨s.input.cursor, s.input.unreadable, s.accumulator, s.count, s.mask⟩
    ⟨{ s.input with cursor := restored.cursor, unreadable := 0 },
      restored.accumulator, restored.count, restored.mask⟩
  else { s with input := { s.input with unreadable := 0 } }

private def transfer (capture : Bool) (out : Array Nat) (s : HuffmanBits)
    (n : Nat) : Nat → Option ByteError × Array Nat × HuffmanBits
  | 0 => (some .shortInput, out, s)
  | fuel + 1 =>
    let cursor := s.input.cursor
    let take := min n (s.input.buffer.size - cursor)
    let out := if capture then out ++ s.input.buffer.extract cursor (cursor + take) else out
    let next := { s with input := { s.input with cursor := cursor + take } }
    if n == take then (none, out, next)
    else
      let (err, filled) := fill next.input
      let next := { next with input := filled }
      match err with
      | some e => (some e, out, next)
      | none => transfer capture out next (n - take) fuel

def readFull (s : HuffmanBits) (destination : Array Nat) :
    Option ByteError × Array Nat × HuffmanBits :=
  let (err, copied, next) :=
    transfer true #[] (beginRaw s) destination.size (s.input.remaining.length + 2)
  (err, copied ++ destination.extract copied.size destination.size, next)

def ignore (s : HuffmanBits) (n : Nat) : Option ByteError × HuffmanBits :=
  let (err, _, next) := transfer false #[] (beginRaw s) n (s.input.remaining.length + 2)
  (err, next)

private theorem beginRaw_clearsUnreadable (s : HuffmanBits) :
    (beginRaw s).input.unreadable = 0 := by
  unfold beginRaw
  split <;> rfl

theorem ignore_zero_clearsUnreadable (s : HuffmanBits) :
    (ignore s 0).2.input.unreadable = 0 := by
  simpa [ignore, transfer] using beginRaw_clearsUnreadable s

theorem readFull_partial_preservesTail :
    (readFull ⟨⟨#[255], 0, 0, []⟩, 0, 0, 0⟩ #[165, 165]).2.1 = #[255, 165] := rfl

end GoLean.Image.Jpeg
