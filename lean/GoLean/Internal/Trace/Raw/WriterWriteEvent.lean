import GoLean.Encoding.Binary.VarintAppend

namespace GoLean.Internal.Trace.Raw

open GoLean.Encoding.Binary (uvarintBytes)

/-- Go 1.27.0, src/internal/trace/raw/writer.go:36–74.
The event spec supplies the fixed argument count and the stack and data flags.
Failure 1 or 2 represents an error at the corresponding write call. -/
def writerWriteEvent (sameVersion : Bool) (fixed : Nat) (stack hasData : Bool)
    (event : BitVec 8) (args : List Nat) (data buffer : List (BitVec 8)) (failure : Nat) :
    Nat × List (List (BitVec 8)) × List (BitVec 8) :=
  if !sameVersion then (3, [], buffer)
  else
    let selected := if stack then args else args.take fixed
    let headerBytes := buffer ++ [event] ++ selected.flatMap uvarintBytes ++
      (if hasData then uvarintBytes data.length else [])
    if failure == 1 then (1, [headerBytes], [])
    else if hasData then (if failure == 2 then 2 else 0, [headerBytes, data], [])
    else (0, [headerBytes], [])

theorem writerWriteEvent_mismatch (fixed : Nat) (stack hasData : Bool)
    (event : BitVec 8) (args : List Nat) (data buffer : List (BitVec 8)) (failure : Nat) :
    writerWriteEvent false fixed stack hasData event args data buffer failure = (3, [], buffer) := rfl

theorem writerWriteEvent_bufferCleared (fixed : Nat) (stack hasData : Bool)
    (event : BitVec 8) (args : List Nat) (data buffer : List (BitVec 8)) (failure : Nat) :
    (writerWriteEvent true fixed stack hasData event args data buffer failure).2.2 = [] := by
  by_cases first : failure = 1 <;> cases hasData <;> simp [writerWriteEvent, first]

end GoLean.Internal.Trace.Raw
