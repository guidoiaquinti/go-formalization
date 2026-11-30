import GoLean.Encoding.Json.JsontextReadToken

namespace GoLean.Encoding.Json

private def finishArray (input : List Nat) (offset : Nat) (stack : TokenStack.Machine) :
    Nat → Except String Nat
  | 0 => .error "syntax"
  | fuel + 1 => do
    let (_, next, state) ← readJsontextToken input offset stack
    if TokenStack.depth state == 1 then return next
    finishArray input next state fuel

/-- Go 1.27.0 encoding/json/jsontext/decode.go:677–777. For root arrays,
null and Boolean values, a token scan models the extent of consumeValue.
No offset is committed until the entire value succeeds. -/
def readJsontextValue (input : List Nat) (offset : Nat) : (Except String (List Nat)) × Nat :=
  let start := offset + Wire.consumeWhitespace (input.drop offset)
  let result := do
    let (kind, next, state) ← readJsontextToken input offset {}
    if kind == 91 then finishArray input next state (input.length - next)
    else pure next
  match result with
  | .error err => (.error err, offset)
  | .ok next => (.ok (input.drop start |>.take (next - start)), next)

theorem readJsontextValue_errorPreservesOffset (input : List Nat) (offset : Nat)
    (err : String) (failed : (readJsontextValue input offset).1 = .error err) :
    (readJsontextValue input offset).2 = offset := by
  simp only [readJsontextValue] at failed ⊢
  split <;> simp_all

theorem readJsontextValue_arrayPreservesInteriorWhitespace :
    readJsontextValue [32, 91, 32, 93, 32] 0 = (.ok [91, 32, 93], 4) := rfl

end GoLean.Encoding.Json
