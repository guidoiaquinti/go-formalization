import GoLean.Compress.Flate.HCode

namespace GoLean.Compress.Flate.BitWriter

structure Writer where
  bits : BitVec 64
  nbits : UInt8
  nbytes : Nat
  buffer : Array Nat
  previous : Nat
  eob : HCode
  error : Nat
  sink : Nat
  writes : List (Array Nat) := []

/-- Go 1.27.0 compress/flate/huffman_bit_writer.go:235–240. -/
def write (w : Writer) (data : Array Nat) : Writer :=
  if w.error != 0 then w else
  let failure := w.sink == 1 || (w.sink == 3 && w.writes.length == 1)
  { w with writes := w.writes ++ [data], error := if failure then 2 else 0 }

private def flushChunk (w : Writer) : Writer :=
  let bytes := (List.range 8).foldl (fun acc i =>
    acc.set! (w.nbytes + i) ((w.bits >>> (8 * i)).toNat % 256)) w.buffer
  let updated := { w with bits := w.bits >>> 48, nbits := w.nbits - 48, buffer := bytes }
  let n := w.nbytes + 6
  if n < 246 then { updated with nbytes := n }
  else if updated.error != 0 then updated
  else { write updated (bytes.extract 0 n) with nbytes := 0 }

/-- Go 1.27.0 compress/flate/huffman_bit_writer.go:448–468. -/
def flushBits (w : Writer) : Writer := flushChunk w

private def push (w : Writer) (value : BitVec 64) (width : UInt8) : Writer :=
  let updated := { w with bits := w.bits ||| (value <<< (w.nbits.toNat % 64)), nbits := w.nbits + width }
  if updated.nbits >= 48 then flushBits updated else updated

/-- Go 1.27.0 compress/flate/huffman_bit_writer.go:243–249. -/
def writeBits (w : Writer) (value : BitVec 32) (width : UInt8) : Writer :=
  push w (value.signExtend 64) width

/-- Go 1.27.0 compress/flate/huffman_bit_writer.go:439–445. -/
def writeCode (w : Writer) (word : HCode) : Writer :=
  push w (hCodeCode64 word) (UInt8.ofNat (hCodeLen word).toNat)

private def drain (w : Writer) : Writer × Nat :=
  let count := (w.nbits.toNat + 7) / 8
  let bytes := (List.range count).foldl (fun acc i =>
    acc.set! (w.nbytes + i) ((w.bits >>> (8 * i)).toNat % 256)) w.buffer
  ({ w with buffer := bytes, nbits := 0, bits := w.bits >>> (8 * count) }, w.nbytes + count)

/-- Go 1.27.0 compress/flate/huffman_bit_writer.go:252–275. -/
def writeBytes (w : Writer) (bytes : Array Nat) : Writer :=
  if w.error != 0 then w
  else if w.nbits.toNat % 8 != 0 then { w with error := 3 }
  else
    let (drained, n) := drain w
    let sent := if n == 0 then drained else write drained (drained.buffer.extract 0 n)
    write { sent with nbytes := 0 } bytes

private def endPrevious (w : Writer) : Writer :=
  if w.previous == 0 then w else { writeCode w w.eob with previous := 0 }

/-- Go 1.27.0 compress/flate/huffman_bit_writer.go:205–231. -/
def flush (w : Writer) : Writer :=
  if w.error != 0 then { w with nbits := 0 } else
  let (drained, n) := drain (endPrevious w)
  let cleared := { drained with bits := 0 }
  let sent := if n == 0 then cleared else write cleared (cleared.buffer.extract 0 n)
  { sent with nbytes := 0 }

/-- Go 1.27.0 compress/flate/huffman_bit_writer.go:549–565. -/
def writeFixedHeader (w : Writer) (eof : Bool) : Writer :=
  if w.error != 0 then w
  else writeBits (endPrevious w) (if eof then 3 else 2) 3

/-- Go 1.27.0 compress/flate/huffman_bit_writer.go:519–546, for 16-bit lengths. -/
def writeStoredHeader (w : Writer) (length : BitVec 16) (eof : Bool) : Writer :=
  if w.error != 0 then w else
  let w := endPrevious w
  if length == 0 && eof then flush (writeBits (writeFixedHeader w eof) 0 7)
  else
    let aligned := flush (writeBits w (if eof then 1 else 0) 3)
    writeBits (writeBits aligned (length.zeroExtend 32) 16) ((~~~length).zeroExtend 32) 16

theorem write_sticky (w : Writer) (data : Array Nat) (failed : w.error ≠ 0) :
    write w data = w := by simp [write, failed]

theorem flushBits_shift (w : Writer) : (flushBits w).bits = w.bits >>> 48 := by
  simp only [flushBits, flushChunk]
  split
  · rfl
  · split
    · rfl
    · simp only [write]
      split <;> rfl

theorem writeBits_unflushed (w : Writer) (value : BitVec 32) (width : UInt8)
    (room : ¬ w.nbits + width ≥ 48) :
    (writeBits w value width).bits = w.bits ||| (value.signExtend 64 <<< (w.nbits.toNat % 64)) := by
  simp [writeBits, push, room]

theorem writeCode_unflushed (w : Writer) (word : HCode)
    (room : ¬ w.nbits + UInt8.ofNat (hCodeLen word).toNat ≥ 48) :
    (writeCode w word).nbits = w.nbits + UInt8.ofNat (hCodeLen word).toNat := by
  simp only [writeCode, push, ite_eq_right room]

theorem writeBytes_unaligned (w : Writer) (data : Array Nat)
    (ready : w.error = 0) (unaligned : w.nbits.toNat % 8 ≠ 0) :
    writeBytes w data = { w with error := 3 } := by
  simp [writeBytes, ready, unaligned]

theorem flush_sticky (w : Writer) (failed : w.error ≠ 0) :
    flush w = { w with nbits := 0 } := by simp [flush, failed]

theorem writeFixedHeader_final (w : Writer) (ready : w.error = 0) (ended : w.previous = 0) :
    writeFixedHeader w true = writeBits w 3 3 := by simp [writeFixedHeader, endPrevious, ready, ended]

theorem writeStoredHeader_sticky (w : Writer) (length : BitVec 16) (eof : Bool)
    (failed : w.error ≠ 0) : writeStoredHeader w length eof = w := by
  simp [writeStoredHeader, failed]

end GoLean.Compress.Flate.BitWriter
