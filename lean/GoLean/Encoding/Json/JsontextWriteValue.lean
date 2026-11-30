import GoLean.Encoding.Json.ReformatArray

namespace GoLean.Encoding.Json

/-- Go 1.27.0 encoding/json/jsontext/encode.go:524–605, 159–167.
Models the stream root, a successful writer, and raw scalars or flat arrays.
At the root the delimiter is empty and successful state transitions return
to root, so only the accumulated output is carried between calls. -/
def writeJsontextValue (commaSpace : Bool) (out input : List Nat) (emitNewline : Bool := true) : Bool × List Nat :=
  let rejectContainer : ReformatContainer := fun dst _ _ => (dst, 0, 2)
  let scalar : ReformatContainer := fun dst src depth =>
    reformatValue {} dst src depth rejectContainer rejectContainer
  let array : ReformatContainer := fun dst src depth =>
    let r := reformatArray false commaSpace [] [] dst src depth scalar
    (r.output, r.consumed, r.issue)
  let src := input.drop (Wire.consumeWhitespace input)
  let (staged, consumed, issue) := reformatValue {} out src 1 rejectContainer array
  let trailing := src.drop consumed
  if issue != 0 || Wire.consumeWhitespace trailing != trailing.length then (false, out)
  else (true, staged ++ (if emitNewline then [10] else []))

theorem writeJsontextValue_errorPreservesOutput (space : Bool) (out input : List Nat)
    (failed : (writeJsontextValue space out input).1 = false) :
    (writeJsontextValue space out input).2 = out := by
  simp only [writeJsontextValue] at failed ⊢
  split <;> simp_all

theorem writeJsontextValue_rejectsSecondRootValue (space : Bool) (out : List Nat) :
    writeJsontextValue space out [116, 114, 117, 101, 32, 110, 117, 108, 108] =
      (false, out) := rfl

end GoLean.Encoding.Json
