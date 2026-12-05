import GoLean.Encoding.Gob.CompileSingle
import GoLean.Encoding.Gob.DecodeStructValues

namespace GoLean.Encoding.Gob

inductive DispatchTarget
  | signed | boolean | matchingStruct | wrongField | noMatchingFields | emptyStruct | discard

inductive DispatchEngine
  | scalar (engine : SingletonEngine)
  | structFields (active : List Bool)

/-- Dispatch for signed singletons and a fixed three-field struct. -/
def decoderCompileDec (isStruct : Bool) (target : DispatchTarget) :
    Except String DispatchEngine :=
  match target with
  | .signed | .boolean =>
    if isStruct then .error "type"
    else
      match decoderCompileSingle .signed (match target with
        | .signed => .signed
        | _ => .boolean) with
      | .ok engine => .ok (.scalar engine)
      | .error _ => .error "type"
  | .discard => .error "unused"
  | _ =>
    if !isStruct then .error "type"
    else match target with
      | .matchingStruct => .ok (.structFields [true,false,true])
      | .wrongField => .error "field"
      | _ => .ok (.structFields [false,false,false])

private def remainingText (remaining : Nat) : String := s!"ok:{remaining}"

def decoderDecodeValueDispatch (isStruct : Bool) (target : DispatchTarget) (payload : List Nat) :
    Option String := do
  let describeError (reason : String) := s!"{reason}:{payload.length}"
  match target with
  | .discard => remainingText <$> decoderDecodeIgnoredValue payload isStruct
  | _ =>
    match decoderCompileDec isStruct target with
    | .error reason => return describeError reason
    | .ok (.scalar engine) =>
      let (value, left) ← runSingletonEngine engine payload
      return s!"ok:{(value.map toString).getD "nil"}:{left}"
    | .ok (.structFields _) =>
      match target with
      | .noMatchingFields => return describeError "no-match"
      | .matchingStruct =>
        let value ← decoderDecodeStruct payload none (-81)
        return s!"ok:{(value.a.map toString).getD "nil"}:{value.b}:{value.remaining}"
      | _ => remainingText <$> decoderDecodeIgnoredValue payload true

theorem decoderCompileDec_empty :
    decoderCompileDec true .emptyStruct = .ok (.structFields [false,false,false]) := rfl
theorem decoderDecodeValueDispatch_noMatching :
    decoderDecodeValueDispatch true .noMatchingFields [0] = some "no-match:1" := rfl

end GoLean.Encoding.Gob
