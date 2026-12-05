import GoLean.Mime.QuotedPrintable.WriterBuffer

namespace GoLean.Mime.QuotedPrintable

structure WriteState where
  buffer : WriterState
  calls : List (List (BitVec 8))

abbrev Writer := Nat → List (BitVec 8) → Bool

private def attempt (writer : Writer) (state : WriteState)
    (operation : WriteCallback → WriterState → WriterResult) : WriteState × Bool :=
  let (next, failed, attempted) := operation (writer state.calls.length) state.buffer
  (⟨next,state.calls ++ attempted.toList⟩,failed)

/-- Go 1.27.0 mime/quotedprintable/writer.go:76–110, for a buffer in range. -/
def writePlain (writer : Writer) (state : WriteState) :
    List (BitVec 8) → WriteState × Bool
  | [] => (state,false)
  | byte :: rest =>
    if byte == 10 || byte == 13 then
      if state.buffer.cr && byte == 10 then
        writePlain writer {state with buffer.cr := false} rest
      else
        let state := {state with buffer.cr := state.buffer.cr || byte == 13}
        let (next,failed) := attempt writer state checkLastByte
        if failed then (next,true)
        else
          let (next,failed) := attempt writer next insertCRLF
          if failed then (next,true) else writePlain writer next rest
    else
      let (next,failed) :=
        if state.buffer.line.length == 75 then attempt writer state insertSoftLineBreak
        else (state,false)
      if failed then (next,true)
      else
        let next := {next with buffer.line := next.buffer.line ++ [byte], buffer.cr := false}
        writePlain writer next rest

private def simple (binary : Bool) (byte : BitVec 8) : Bool :=
  (33 ≤ byte.toNat && byte.toNat ≤ 126 && byte != 61) ||
    isWhitespace byte || (!binary && (byte == 10 || byte == 13))

private def batches (writer : Writer) (state : WriteState) (accepted : Nat)
    (pending : List (BitVec 8)) : List (BitVec 8) → WriteState × Nat × Bool
  | [] =>
    let (next,failed) := writePlain writer state pending
    (next,if failed then accepted else accepted+pending.length,failed)
  | byte :: rest =>
    if simple state.buffer.binary byte then batches writer state accepted (pending ++ [byte]) rest
    else
      let (next,failed) := writePlain writer state pending
      if failed then (next,accepted,true)
      else
        let (next,failed) := attempt writer next (fun callback buffer => encode callback buffer byte)
        let count := accepted+pending.length
        if failed then (next,count,true)
        else batches writer next (count+1) [] rest

/-- Go 1.27.0 mime/quotedprintable/writer.go:31–63. An error in a
plain-byte batch can leave writer activity ahead of the returned count. -/
def write (writer : Writer) (state : WriteState) (input : List (BitVec 8)) :
    WriteState × Nat × Bool :=
  batches writer state 0 [] input

theorem writePlain_empty (writer : Writer) (state : WriteState) :
    writePlain writer state [] = (state,false) := rfl

theorem writePlain_crlf (writer : Writer) (state : WriteState) (pendingCR : state.buffer.cr = true) :
    writePlain writer state [10] = ({state with buffer.cr := false},false) := by
  simp [writePlain, pendingCR]

theorem write_empty (writer : Writer) (state : WriteState) :
    write writer state [] = (state,0,false) := rfl

end GoLean.Mime.QuotedPrintable
