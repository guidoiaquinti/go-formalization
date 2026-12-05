import GoLean.Encoding.Ascii85.Encode

namespace GoLean.Encoding.Ascii85

structure EncoderState where
  pending : List Nat
  failed : Bool
  calls : List (List Nat)

/-- Go 1.27.0 encoding/ascii85/ascii85.go:93. The encoding and writer
are supplied to the transition functions. -/
def newEncoder : EncoderState := ⟨[], false, []⟩

private def send (writer : Nat → List Nat → Bool) (state : EncoderState)
    (bytes : List Nat) : EncoderState :=
  {state with failed := writer state.calls.length bytes, calls := state.calls ++ [bytes]}

private def encodedBytes (source : List Nat) : List Nat :=
  let (destination,count) := encode (List.replicate 1024 0) source
  destination.take count

private def interior
    (writer : Nat → List Nat → Bool) :
    Nat → EncoderState → Nat → List Nat → EncoderState × Nat
  | 0, state, count, input => ({state with pending := input}, count+input.length)
  | fuel+1, state, count, input =>
    if input.length < 4 then ({state with pending := input}, count+input.length)
    else
      let length := min 816 (input.length / 4 * 4)
      let next := send writer state (encodedBytes (input.take length))
      if next.failed then (next, count)
      else interior writer fuel next (count+length) (input.drop length)

/-- Go 1.27.0 encoding/ascii85/ascii85.go:103–149. A writer's Boolean
result records whether it returned an error. Go ignores its byte count. -/
def encoderWrite
    (writer : Nat → List Nat → Bool) (state : EncoderState)
    (input : List Nat) : EncoderState × Nat :=
  if state.failed then (state, 0)
  else if state.pending.isEmpty then interior writer input.length state 0 input
  else
    let amount := min (4-state.pending.length) input.length
    let filled := state.pending ++ input.take amount
    let next := {state with pending := filled}
    if filled.length < 4 then (next, amount)
    else
      let flushed := send writer next (encodedBytes filled)
      if flushed.failed then (flushed, amount)
      else interior writer input.length {flushed with pending := []}
        amount (input.drop amount)

/-- Go 1.27.0 encoding/ascii85/ascii85.go:153–161. A failed flush still
clears the pending buffer. An existing error skips the flush. -/
def encoderClose
    (writer : Nat → List Nat → Bool) (state : EncoderState) : EncoderState :=
  if state.failed || state.pending.isEmpty then state
  else send writer {state with pending := []} (encodedBytes state.pending)

theorem newEncoder_initial :
    newEncoder.pending = [] ∧ newEncoder.failed = false ∧ newEncoder.calls = [] :=
  ⟨rfl,rfl,rfl⟩

theorem encoderWrite_sticky
    (writer : Nat → List Nat → Bool) (state : EncoderState)
    (failed : state.failed = true) (input : List Nat) :
    encoderWrite writer state input = (state, 0) := by
  simp [encoderWrite, failed]

theorem encoderClose_empty
    (writer : Nat → List Nat → Bool) (state : EncoderState)
    (empty : state.pending = []) :
    encoderClose writer state = state := by
  simp [encoderClose, empty]

end GoLean.Encoding.Ascii85
