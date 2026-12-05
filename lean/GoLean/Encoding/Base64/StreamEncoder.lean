import GoLean.Encoding.Base64.Encode

namespace GoLean.Encoding.Base64

structure EncoderState where
  pending : List (BitVec 8)
  failed : Bool
  calls : List (List (BitVec 8))

/-- Go 1.27.0 encoding/base64/base64.go:279–281. The encoding and writer
are supplied to the transition functions. -/
def newEncoder : EncoderState := ⟨[], false, []⟩

private def send (writer : Nat → List (BitVec 8) → Bool) (state : EncoderState)
    (bytes : List (BitVec 8)) : EncoderState :=
  {state with failed := writer state.calls.length bytes, calls := state.calls ++ [bytes]}

private def interior (alphabet : Alphabet) (pad : Option (BitVec 8))
    (writer : Nat → List (BitVec 8) → Bool) :
    Nat → EncoderState → Nat → List (BitVec 8) → EncoderState × Nat
  | 0, state, count, input => ({state with pending := input}, count+input.length)
  | fuel+1, state, count, input =>
    if input.length < 3 then ({state with pending := input}, count+input.length)
    else
      let length := min 768 (input.length / 3 * 3)
      let next := send writer state (encode alphabet pad (input.take length))
      if next.failed then (next, count)
      else interior alphabet pad writer fuel next (count+length) (input.drop length)

/-- Go 1.27.0 encoding/base64/base64.go:216–260. A writer's Boolean
result records whether it returned an error. Go ignores its byte count. -/
def encoderWrite (alphabet : Alphabet) (pad : Option (BitVec 8))
    (writer : Nat → List (BitVec 8) → Bool) (state : EncoderState)
    (input : List (BitVec 8)) : EncoderState × Nat :=
  if state.failed then (state, 0)
  else if state.pending.isEmpty then interior alphabet pad writer input.length state 0 input
  else
    let amount := min (3-state.pending.length) input.length
    let filled := state.pending ++ input.take amount
    let next := {state with pending := filled}
    if filled.length < 3 then (next, amount)
    else
      let flushed := send writer next (encode alphabet pad filled)
      if flushed.failed then (flushed, amount)
      else interior alphabet pad writer input.length {flushed with pending := []}
        amount (input.drop amount)

/-- Go 1.27.0 encoding/base64/base64.go:264–272. A failed flush still
clears the pending buffer. An existing error skips the flush. -/
def encoderClose (alphabet : Alphabet) (pad : Option (BitVec 8))
    (writer : Nat → List (BitVec 8) → Bool) (state : EncoderState) : EncoderState :=
  if state.failed || state.pending.isEmpty then state
  else {send writer state (encode alphabet pad state.pending) with pending := []}

theorem newEncoder_initial :
    newEncoder.pending = [] ∧ newEncoder.failed = false ∧ newEncoder.calls = [] :=
  ⟨rfl,rfl,rfl⟩

theorem encoderWrite_sticky (alphabet : Alphabet) (pad : Option (BitVec 8))
    (writer : Nat → List (BitVec 8) → Bool) (state : EncoderState)
    (failed : state.failed = true) (input : List (BitVec 8)) :
    encoderWrite alphabet pad writer state input = (state, 0) := by
  simp [encoderWrite, failed]

theorem encoderClose_empty (alphabet : Alphabet) (pad : Option (BitVec 8))
    (writer : Nat → List (BitVec 8) → Bool) (state : EncoderState)
    (empty : state.pending = []) :
    encoderClose alphabet pad writer state = state := by
  simp [encoderClose, empty]

end GoLean.Encoding.Base64
