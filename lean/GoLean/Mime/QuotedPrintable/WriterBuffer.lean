import GoLean.Mime.QuotedPrintable.Helpers

namespace GoLean.Mime.QuotedPrintable

structure WriterState where
  line : List (BitVec 8)
  cr : Bool
  binary : Bool

def newWriter : WriterState := ⟨[],false,false⟩

abbrev WriteCallback := List (BitVec 8) → Bool
abbrev WriterResult := WriterState × Bool × Option (List (BitVec 8))

/-- Go 1.27.0 mime/quotedprintable/writer.go:161–168. The callback
reports error presence, and the result includes the attempted write. -/
def flush (write : WriteCallback) (state : WriterState) : WriterResult :=
  let failed := write state.line
  (if failed then state else {state with line := []}, failed, some state.line)

def insertCRLF (write : WriteCallback) (state : WriterState) : WriterResult :=
  flush write {state with line := state.line ++ [13,10]}

def insertSoftLineBreak (write : WriteCallback) (state : WriterState) : WriterResult :=
  insertCRLF write {state with line := state.line ++ [61]}

private def upper (digit : Nat) : BitVec 8 :=
  BitVec.ofNat 8 (if digit < 10 then 48+digit else 55+digit)

def encode (write : WriteCallback) (state : WriterState) (byte : BitVec 8) : WriterResult :=
  let (next, failed, attempted) :=
    if state.line.length > 72 then insertSoftLineBreak write state else (state,false,none)
  if failed then (next,true,attempted)
  else ({next with line := next.line ++ [61, upper (byte.toNat/16), upper (byte.toNat%16)]},
    false,attempted)

def checkLastByte (write : WriteCallback) (state : WriterState) : WriterResult :=
  match state.line.getLast? with
  | none => (state,false,none)
  | some byte =>
    if isWhitespace byte then encode write {state with line := state.line.dropLast} byte
    else (state,false,none)

def close (write : WriteCallback) (state : WriterState) :
    WriterState × Bool × List (List (BitVec 8)) :=
  let (next,failed,first) := checkLastByte write state
  if failed then (next,true,first.toList)
  else
    let (final,failed,second) := flush write next
    (final,failed,first.toList ++ second.toList)

theorem newWriter_initial : newWriter = ⟨[],false,false⟩ := rfl

theorem flush_failure (write : WriteCallback) (state : WriterState)
    (failed : write state.line = true) :
    flush write state = (state,true,some state.line) := by
  simp [flush, failed]

theorem insertCRLF_attempt (write : WriteCallback) (state : WriterState) :
    (insertCRLF write state).2.2 = some (state.line ++ [13,10]) := rfl

theorem insertSoftLineBreak_attempt (write : WriteCallback) (state : WriterState) :
    (insertSoftLineBreak write state).2.2 = some (state.line ++ [61,13,10]) := by
  simp [insertSoftLineBreak, insertCRLF, flush, List.append_assoc]

theorem encode_zero (write : WriteCallback) :
    encode write newWriter 0 = (⟨[61,48,48],false,false⟩,false,none) := rfl

theorem checkLastByte_empty (write : WriteCallback) :
    checkLastByte write newWriter = (newWriter,false,none) := rfl

theorem close_empty (write : WriteCallback) :
    close write newWriter = (newWriter,write [],[[]]) := by
  cases h : write [] <;> simp [close, checkLastByte, newWriter, flush, h]

end GoLean.Mime.QuotedPrintable
