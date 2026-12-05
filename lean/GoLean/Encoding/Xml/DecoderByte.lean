import Init.Data.BitVec.Lemmas

namespace GoLean.Encoding.Xml

inductive DecoderReadError where
  | eof
  | prior (identity : Nat)

structure DecoderByteState (w : Nat) where
  offset : BitVec 64
  lineStart : BitVec 64
  line : BitVec w
  nextByte : BitVec w
  reader : Option (List UInt8)
  reads : Nat
  saved : Option (List UInt8)
  err : Option DecoderReadError

private def advanceByte {w : Nat} (d : DecoderByteState w) (b : UInt8) :
    DecoderByteState w :=
  let d := if b == 10 then { d with line := d.line + 1, lineStart := d.offset + 1 } else d
  { d with offset := d.offset + 1 }

/-- Go 1.27.0 src/encoding/xml/xml.go:914–935. Model a finite byte reader
    and its EOF; the reader call count captures whether ReadByte is invoked.
    A missing result represents a nil dereference. -/
def decoderGetc {w : Nat} (input : Option (DecoderByteState w)) :
    Option (UInt8 × Bool × DecoderByteState w) := do
  let d ← input
  if d.err.isSome then
    return (0, false, d)
  if 0 ≤ d.nextByte.toInt then
    let b := UInt8.ofNat d.nextByte.toNat
    return (b, true, advanceByte { d with nextByte := -1 } b)
  let reader ← d.reader
  match reader with
  | [] => return (0, false, { d with reads := d.reads + 1, err := some .eof })
  | b :: rest =>
    let d := { d with
      reader := some rest
      reads := d.reads + 1
      saved := d.saved.map (fun bytes => bytes ++ [b]) }
    return (b, true, advanceByte d b)

/-- Go 1.27.0 src/encoding/xml/xml.go:976–982. Replace the pending byte,
    decrement the offset, and decrement the line only for a newline. -/
def decoderUngetc {w : Nat} (input : Option (DecoderByteState w)) (b : UInt8) :
    Option (DecoderByteState w) :=
  input.map fun d =>
    let d := if b == 10 then { d with line := d.line - 1 } else d
    { d with nextByte := BitVec.ofNat w b.toNat, offset := d.offset - 1 }

theorem decoderGetc_blocked {w : Nat} (d : DecoderByteState w) (err : DecoderReadError)
    (stored : d.err = some err) : decoderGetc (some d) = some (0, false, d) := by
  simp [decoderGetc, stored]

theorem decoderGetc_pending {w : Nat} (d : DecoderByteState w) (clear : d.err = none)
    (pending : 0 ≤ d.nextByte.toInt) :
    let b := UInt8.ofNat d.nextByte.toNat
    decoderGetc (some d) = some (b, true, { d with
      nextByte := -1
      offset := d.offset + 1
      line := d.line + (if b = 10 then 1 else 0)
      lineStart := if b = 10 then d.offset + 1 else d.lineStart }) := by
  dsimp
  by_cases newline : UInt8.ofNat d.nextByte.toNat = 10
  · simp [decoderGetc, clear, pending, advanceByte, newline]
  · simp [decoderGetc, clear, pending, advanceByte, newline]

theorem decoderGetc_read {w : Nat} (d : DecoderByteState w) (clear : d.err = none)
    (noPending : d.nextByte.toInt < 0) (b : UInt8) (rest : List UInt8)
    (remaining : d.reader = some (b :: rest)) :
    decoderGetc (some d) = some (b, true, { d with
      reader := some rest
      reads := d.reads + 1
      saved := d.saved.map (fun bytes => bytes ++ [b])
      offset := d.offset + 1
      line := d.line + (if b = 10 then 1 else 0)
      lineStart := if b = 10 then d.offset + 1 else d.lineStart }) := by
  have notPending : ¬ 0 ≤ d.nextByte.toInt := by omega
  by_cases newline : b = 10
  · simp [decoderGetc, clear, notPending, remaining, advanceByte, newline]
  · simp [decoderGetc, clear, notPending, remaining, advanceByte, newline]

theorem decoderGetc_end {w : Nat} (d : DecoderByteState w) (clear : d.err = none)
    (noPending : d.nextByte.toInt < 0) (empty : d.reader = some []) :
    decoderGetc (some d) = some (0, false, { d with reads := d.reads + 1, err := some .eof }) := by
  have notPending : ¬ 0 ≤ d.nextByte.toInt := by omega
  simp [decoderGetc, clear, notPending, empty]

theorem decoderGetc_panics {w : Nat} (d : DecoderByteState w) (clear : d.err = none)
    (noPending : d.nextByte.toInt < 0) (missing : d.reader = none) :
    decoderGetc (w := w) none = none ∧ decoderGetc (some d) = none := by
  have notPending : ¬ 0 ≤ d.nextByte.toInt := by omega
  simp [decoderGetc, clear, notPending, missing]

theorem decoderUngetc_spec {w : Nat} (d : DecoderByteState w) (b : UInt8) :
    decoderUngetc (some d) b =
      some { d with
        nextByte := BitVec.ofNat w b.toNat
        offset := d.offset - 1
        line := d.line - (if b = 10 then 1 else 0) } ∧
    decoderUngetc (w := w) none b = none := by
  by_cases newline : b = 10
  · simp [decoderUngetc, newline]
  · simp [decoderUngetc, newline]

end GoLean.Encoding.Xml
