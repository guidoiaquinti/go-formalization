import GoLean.Encoding.Ascii85.Decode

namespace GoLean.Encoding.Ascii85

structure DecoderState where
  input : List Nat
  output : List Nat
  error : Nat
  readError : Nat

def newDecoder : DecoderState := ⟨[],[],0,0⟩

abbrev Reader (Source : Type) := Source → Nat → List Nat × Nat × Source

private def drain (state : DecoderState) (destination : List Nat) :
    DecoderState × Nat × List Nat :=
  let written := state.output.take destination.length
  ({state with output := state.output.drop written.length},written.length,
    written ++ destination.drop written.length)

private def loop (read : Reader Source) (destination : List Nat) :
    Nat → DecoderState → Source → DecoderState × Source × Nat × Nat × List Nat
  | 0, state, source => (state,source,0,state.error,destination)
  | fuel+1, state, source =>
    if !state.output.isEmpty then
      let (state,count,dest) := drain state destination
      (state,source,count,0,dest)
    else
      let result := decode (List.replicate 1024 0) state.input (state.readError != 0)
      let error := result.failure.elim 0 (·+4)
      let state := {state with error := error}
      if result.written > 0 then
        let buffered : DecoderState := ⟨state.input.drop result.consumed,
          result.destination.take result.written,error,state.readError⟩
        loop read destination fuel buffered source
      else if error != 0 then (state,source,0,error,destination)
      else
        let compacted := state.input.filter (· > 32)
        let state := {state with input := compacted}
        if state.readError != 0 then
          ({state with error := state.readError},source,0,state.readError,destination)
        else
          let (bytes,readError,source) := read source (1024-compacted.length)
          loop read destination fuel ⟨compacted ++ bytes,[],0,readError⟩ source

/-- Go 1.27.0 encoding/ascii85/ascii85.go:255–317. The budget bounds
the finite reader script, including intermediate decode and drain steps. -/
def decoderRead (read : Reader Source) (budget : Nat) (state : DecoderState)
    (source : Source) (destination : List Nat) : DecoderState × Source × Nat × Nat × List Nat :=
  if destination.isEmpty then (state,source,0,0,destination)
  else if state.error != 0 then (state,source,0,state.error,destination)
  else loop read destination budget state source

theorem newDecoder_initial : newDecoder = ⟨[],[],0,0⟩ := rfl

theorem decoderRead_empty (read : Reader Source) (budget : Nat) (state : DecoderState)
    (source : Source) : decoderRead read budget state source [] = (state,source,0,0,[]) := rfl

theorem decoderRead_sticky (read : Reader Source) (budget : Nat) (state : DecoderState)
    (source : Source) (destination : List Nat) (nonempty : destination ≠ [])
    (failed : state.error ≠ 0) :
    decoderRead read budget state source destination =
      (state,source,0,state.error,destination) := by
  simp [decoderRead, nonempty, failed]

end GoLean.Encoding.Ascii85
