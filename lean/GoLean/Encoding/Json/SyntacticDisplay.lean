import GoLean.Encoding.Json.Pointer
import GoLean.Encoding.Json.Wire.ParseCompare
import GoLean.Strconv.QuoteString

namespace GoLean.Encoding.Json.SyntacticDisplay

abbrev Bytes := List Nat

inductive ErrorCause where
  | absent
  | duplicate
  | message (text : Bytes)
  | panic

structure SyntacticError where
  offset : Int
  pointer : Bytes
  cause : ErrorCause

private def bytes (s : String) : Bytes := s.toUTF8.data.toList.map UInt8.toNat
private def quote := GoLean.Strconv.QuoteString.quote

private def start (error : SyntacticError) : Option (Bytes × Bytes × Int) :=
  match error.cause with
  | .absent => some (bytes "syntactic error", error.pointer, error.offset)
  | .message text => some (text, error.pointer, error.offset)
  | .panic => none
  | .duplicate =>
    let name := GoLean.Encoding.Json.Pointer.lastToken error.pointer
    let parent := GoLean.Encoding.Json.Pointer.parent error.pointer
    some (bytes "duplicate object member name " ++ quote name, parent, 0)

/-- Go 1.27.0 encoding/json/jsontext/errors.go:120–141. The pointer and
quote helpers retain their byte semantics under the two diagnostic branches. -/
def syntacticErrorError (receiver : Option SyntacticError) : Option Bytes := do
  let error ← receiver
  let (initial, pointer, offset) ← start error
  let position := if pointer.isEmpty then []
    else bytes " within " ++ quote (GoLean.Encoding.Json.Wire.truncatePointer pointer 100)
  let suffix := if offset > 0 then bytes (" after offset " ++ toString offset) else []
  return bytes "jsontext: " ++ initial ++ position ++ suffix

theorem syntacticErrorError_duplicateOffset (pointer : Bytes) (first second : Int) :
    syntacticErrorError (some ⟨first, pointer, .duplicate⟩) =
      syntacticErrorError (some ⟨second, pointer, .duplicate⟩) := rfl

theorem syntacticErrorError_default :
    syntacticErrorError (some ⟨0, [], .absent⟩) = some (bytes "jsontext: syntactic error") := rfl

end GoLean.Encoding.Json.SyntacticDisplay
