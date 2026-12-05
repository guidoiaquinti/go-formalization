import GoLean.Image.Jpeg.ByteInput

namespace GoLean.Image.Jpeg

/-- Go 1.27.0 image/jpeg/huffman.go:48–105 and 241–264.
Counts and requests are nonnegative and below 16 on entry. -/
structure HuffmanBits where
  input : ByteInput
  accumulator : UInt32
  count : Nat
  mask : UInt32

private def appendByte (s : HuffmanBits) (byte : Nat) : HuffmanBits :=
  { s with accumulator := (s.accumulator <<< 8) ||| byte.toUInt32
           count := s.count + 8
           mask := if s.mask == 0 then 128 else s.mask <<< 8 }

private def ensureLoop (target : Nat) : Nat → HuffmanBits → Option ByteError × HuffmanBits
  | 0, s => (some .shortInput, s)
  | fuel + 1, s =>
    let (result, input) := readByteStuffedByte s.input
    let s := { s with input }
    match result with
    | .error e => (some e, s)
    | .ok byte =>
      let next := appendByte s byte
      if next.count ≥ target then (none, next) else ensureLoop target fuel next

/-- A short input error represents Go's errShortHuffmanData at this layer. -/
def ensureNBits (s : HuffmanBits) (target : Nat) : Option ByteError × HuffmanBits :=
  ensureLoop target (target / 8 + 1) s

private def consume (s : HuffmanBits) (n : Nat) : HuffmanBits :=
  { s with count := s.count - n, mask := s.mask >>> n.toUInt32 }

def decodeBit (s : HuffmanBits) : Except ByteError Bool × HuffmanBits :=
  let (err, next) := if s.count == 0 then ensureNBits s 1 else (none, s)
  match err with
  | some e => (.error e, next)
  | none => (.ok (next.accumulator &&& next.mask != 0), consume next 1)

def decodeBits (s : HuffmanBits) (n : Nat) : Except ByteError UInt32 × HuffmanBits :=
  let (err, next) := if s.count < n then ensureNBits s n else (none, s)
  match err with
  | some e => (.error e, next)
  | none =>
    let after := consume next n
    (.ok ((next.accumulator >>> after.count.toUInt32) &&& ((1 <<< n.toUInt32) - 1)), after)

def receiveExtend (s : HuffmanBits) (n : Nat) : Except ByteError Int × HuffmanBits :=
  let (result, next) := decodeBits s n
  let extended := result.map fun word =>
    let scale : Int := (2 : Nat)^n
    let x : Int := word.toNat
    if n > 0 && x < scale / 2 then x + 1 - scale else x
  (extended, next)

theorem ensureNBits_consumesBufferedZero :
    (ensureNBits ⟨⟨#[0, 1], 0, 0, []⟩, 0, 0, 0⟩ 1).2.mask = 128 := rfl

theorem decodeBit_bufferedCount (s : HuffmanBits) (h : s.count ≠ 0) :
    (decodeBit s).2.count = s.count - 1 := by simp [decodeBit, h, consume]

theorem decodeBits_bufferedCount (s : HuffmanBits) (n : Nat) (h : n ≤ s.count) :
    (decodeBits s n).2.count = s.count - n := by
  simp [decodeBits, Nat.not_lt_of_ge h, consume]

theorem receiveExtend_negativeOne :
    (receiveExtend ⟨⟨#[], 0, 0, []⟩, 0, 1, 1⟩ 1).1 = .ok (-1) := rfl

end GoLean.Image.Jpeg
