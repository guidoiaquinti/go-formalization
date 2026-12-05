import GoLean.Encoding.Base32.Decode

namespace GoLean.Encoding.Base32

structure DecoderState where
  input : List Nat
  output : List Nat
  error : Nat
  ended : Bool

def newDecoder : DecoderState := ⟨[], [], 0, false⟩

abbrev Reader (Source : Type) := Source → Nat → List Nat × Nat × Source

private def collect (read : Reader Source) (capacity minimum : Nat) :
    Nat → Source → List Nat → Nat → List Nat × Nat × Source
  | 0, source, bytes, error => (bytes,error,source)
  | fuel+1, source, bytes, error =>
    if bytes.length ≥ minimum || error != 0 then (bytes,error,source)
    else
      let (next, failure, rest) := read source (capacity-bytes.length)
      collect read capacity minimum fuel rest (bytes ++ next) failure

/-- Go 1.27.0 encoding/base32/base32.go:437–454.
Error codes 0, 1 and 2 represent nil, EOF and unexpected EOF. -/
def readEncodedData (read : Reader Source) (budget capacity minimum : Nat)
    (expectsPadding : Bool) (source : Source) : List Nat × Nat × Source :=
  let (bytes,error,source) := collect read capacity minimum budget source [] 0
  let incomplete := bytes.length < minimum && !bytes.isEmpty
  let pending := expectsPadding && minimum < 8 && bytes.isEmpty
  (bytes, if error == 1 && (incomplete || pending) then 2 else error, source)

private def drain (state : DecoderState) (destination : List Nat) :
    DecoderState × Nat × Nat × List Nat :=
  let written := state.output.take destination.length
  let state := {state with output := state.output.drop written.length}
  (state, written.length, if state.output.isEmpty then state.error else 0,
    written ++ destination.drop written.length)

/-- Go 1.27.0 encoding/base32/base32.go:456–535. The reader supplied
to the model has already applied newline filtering. -/
def decoderRead (enc : Decoding) (read : Reader Source) (budget : Nat) (state : DecoderState)
    (source : Source) (destination : List Nat) : DecoderState × Source × Nat × Nat × List Nat :=
  if !state.output.isEmpty then
    let (state,count,error,destination) := drain state destination
    (state,source,count,error,destination)
  else if state.error != 0 then (state,source,0,state.error,destination)
  else
    let limit := min 1024 (max 8 ((destination.length+4)/5*8))
    if state.input.length > limit then (state,source,0,1001,destination)
    else
      let minimum := if enc.pad.isSome then 8-state.input.length else 1
      let (bytes,readError,source) := readEncodedData read budget (limit-state.input.length)
        minimum enc.pad.isSome source
      let state := {state with input := state.input ++ bytes, error := readError}
      if state.input.length < minimum then (state,source,0,state.error,destination)
      else if !bytes.isEmpty && state.ended then (state,source,0,4,destination)
      else
        let consumed := if enc.pad.isNone then state.input.length else state.input.length/8*8
        let result := decodeCore enc (state.input.take consumed)
        let error := if readError == 0 || readError == 1 then
          result.failure.elim readError (·+4) else readError
        let state : DecoderState := ⟨state.input.drop consumed,result.bytes,error,result.ended⟩
        let (state,count,error,destination) := drain state destination
        (state,source,count,error,destination)

theorem newDecoder_initial : newDecoder = ⟨[],[],0,false⟩ := rfl

theorem readEncodedData_zero (read : Reader Source) (budget capacity : Nat)
    (pad : Bool) (source : Source) :
    readEncodedData read budget capacity 0 pad source = ([],0,source) := by
  cases budget <;> rfl

theorem decoderRead_sticky (enc : Decoding) (read : Reader Source) (budget : Nat)
    (state : DecoderState) (source : Source) (destination : List Nat)
    (empty : state.output = []) (failed : state.error ≠ 0) :
    decoderRead enc read budget state source destination =
      (state,source,0,state.error,destination) := by
  simp [decoderRead, empty, failed]

end GoLean.Encoding.Base32
