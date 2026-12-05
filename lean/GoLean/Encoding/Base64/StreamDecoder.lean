import GoLean.Encoding.Base64.Decode

namespace GoLean.Encoding.Base64

structure DecoderState where
  input : List Nat
  output : List Nat
  error : Nat
  readError : Nat

/-- Go 1.27.0 encoding/base64/base64.go:643–645. The newline-filtered
reader and encoding are parameters to subsequent transitions. -/
def newDecoder : DecoderState := ⟨[], [], 0, 0⟩

abbrev FilteredRead (Source : Type) := Source → Nat → List Nat × Nat × Source

private def refill (read : FilteredRead Source) (capacity : Nat) :
    Nat → DecoderState → Source → DecoderState × Source
  | 0, state, source => (state, source)
  | fuel+1, state, source =>
    if state.input.length ≥ 4 || state.readError != 0 then (state, source)
    else
      let limit := min 1024 (max 4 (capacity / 3 * 4))
      let (bytes, error, source) := read source (limit-state.input.length)
      refill read capacity fuel
        {state with input := state.input ++ bytes, readError := error} source

private def drain (state : DecoderState) (destination : List Nat) :
    DecoderState × Nat × List Nat :=
  let written := state.output.take destination.length
  ({state with output := state.output.drop written.length}, written.length,
    written ++ destination.drop written.length)

private def errorCode (failure : Option Nat) : Nat := failure.elim 0 (· + 4)

private def readRefilled (enc : Decoding) (wide : Bool) (state : DecoderState)
    (destination : List Nat) : DecoderState × Nat × Nat × List Nat :=
  if state.input.length < 4 then
    if enc.pad.isNone && !state.input.isEmpty then
      let result := decode enc wide (List.replicate 768 0) state.input
      let buffered := ⟨[], result.destination.take result.count, errorCode result.failure, state.readError⟩
      let (state, written, destination) := drain buffered destination
      if written > 0 || !state.output.isEmpty then (state, written, 0, destination)
      else
        let error := if state.error != 0 then state.error else state.readError
        ({state with error := error}, 0, error, destination)
    else
      let error := if state.readError == 1 && !state.input.isEmpty then 2 else state.readError
      ({state with error := error}, 0, error, destination)
  else
    let size := state.input.length / 4
    let source := state.input.take (size*4)
    let remainder := state.input.drop (size*4)
    if size*3 > destination.length then
      let result := decode enc wide (List.replicate 768 0) source
      let buffered := ⟨remainder, result.destination.take result.count, errorCode result.failure, state.readError⟩
      let (state, written, destination) := drain buffered destination
      (state, written, state.error, destination)
    else
      let result := decode enc wide destination source
      let error := errorCode result.failure
      ({state with input := remainder, error := error}, result.count, error, result.destination)

/-- Go 1.27.0 encoding/base64/base64.go:441–503. The refill budget
bounds the number of callback results in the modeled reader script. -/
def decoderRead (enc : Decoding) (wide : Bool) (read : FilteredRead Source) (budget : Nat)
    (state : DecoderState) (source : Source) (destination : List Nat) :
    DecoderState × Source × Nat × Nat × List Nat :=
  if !state.output.isEmpty then
    let (state, count, destination) := drain state destination
    (state, source, count, 0, destination)
  else if state.error != 0 then (state, source, 0, state.error, destination)
  else
    let (state, source) := refill read destination.length budget state source
    let (state, count, error, destination) := readRefilled enc wide state destination
    (state, source, count, error, destination)

theorem newDecoder_initial : newDecoder = ⟨[], [], 0, 0⟩ := rfl

theorem decoderRead_sticky (enc : Decoding) (wide : Bool) (read : FilteredRead Source)
    (budget : Nat) (state : DecoderState) (source : Source) (destination : List Nat)
    (empty : state.output = []) (failed : state.error ≠ 0) :
    decoderRead enc wide read budget state source destination =
      (state, source, 0, state.error, destination) := by
  simp [decoderRead, empty, failed]

end GoLean.Encoding.Base64
