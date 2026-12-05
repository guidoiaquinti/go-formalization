import GoLean.Compress.Bzip2.Header
import GoLean.Compress.Bzip2.CRC
import GoLean.Compress.Bzip2.ReadFromBlock

namespace GoLean.Compress.Bzip2

structure ReadFlow where
  header : HeaderState
  setupDone : Bool := false
  eof : Bool := false
  table : Array Nat := #[]
  rle : RLEState := { position := 0 }
  blockCRC : BitVec 32 := 0
  wantBlockCRC : BitVec 32 := 0

abbrev ReadResult := List Nat × String × ReadFlow

private def flow (capacity : Nat) (state : ReadFlow) : Nat → ReadResult
  | 0 => ([], "fuel", state)
  | fuel + 1 =>
    let (output, rle) := readFromBlock state.table capacity state.rle
    let state := {state with rle}
    if !output.isEmpty || capacity == 0 then
      (output, "ok", {state with blockCRC := updateCRC state.blockCRC (output.map (BitVec.ofNat 8))})
    else if state.blockCRC != state.wantBlockCRC then
      ([], "block checksum mismatch", state)
    else
      let (marker, bits) := bitReaderReadBits64 state.header.bits 48
      let state := {state with header := {state.header with bits}}
      if marker == 0x314159265359 then ([], "block decoding delegated", state)
      else if marker != 0x177245385090 then ([], "bad magic value found", state)
      else
        let (expected, bits) := bitReaderReadBits64 bits 32
        let state := {state with header := {state.header with bits}}
        if bits.err then ([], "unexpected EOF", state)
        else if state.header.fileCRC != expected.toNat then ([], "file checksum mismatch", state)
        else
          let (_, bits) := bitReaderReadBits64 bits (bits.pending % 8)
          match bits.input with
          | [] => ([], "EOF", {state with eof := true})
          | [_] => ([], "unexpected EOF", {state with header := {state.header with
              bits := {bits with input := [], err := true}}})
          | b :: z :: rest =>
            let state := {state with header := {state.header with bits := {bits with input := rest}}}
            if b != 66 || z != 90 then ([], "bad magic value in continuation file", state)
            else
              let (err, header) := readerSetup state.header false
              let state := {state with header}
              match err with
              | some detail => ([], detail, state)
              | none => flow capacity state fuel

/-- Go 1.27.0, src/compress/bzip2/bzip2.go:163–233.
Covers pending output and end-of-stream processing. Block loading is delegated. -/
def readerReadInternal (capacity : Nat) (state : ReadFlow) : ReadResult :=
  flow capacity state (state.header.bits.input.length + 1)

/-- Go 1.27.0, src/compress/bzip2/bzip2.go:85–108. -/
def readerRead (capacity : Nat) (state : ReadFlow) : ReadResult :=
  if state.eof then ([], "EOF", state)
  else
    let (setupError, header) := if state.setupDone then (none, state.header)
      else readerSetup state.header true
    let state := {state with header}
    if !state.setupDone && header.bits.err then ([], "unexpected EOF", state)
    else match setupError with
    | some detail => ([], detail, state)
    | none =>
      let (output, err, next) := readerReadInternal capacity {state with setupDone := true}
      (output, if next.header.bits.err then "unexpected EOF" else err, next)

theorem readerRead_eof (capacity : Nat) (state : ReadFlow) (eof : state.eof = true) :
    readerRead capacity state = ([], "EOF", state) := by simp [readerRead, eof]

theorem readerReadInternal_empty (state : ReadFlow) :
    (readerReadInternal 0 state).1 = [] := by
  simp [readerReadInternal, flow, readFromBlock_emptyBuffer]

end GoLean.Compress.Bzip2
