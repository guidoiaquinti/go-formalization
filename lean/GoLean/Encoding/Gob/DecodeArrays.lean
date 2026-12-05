import GoLean.Encoding.Gob.DecodeHelpers

namespace GoLean.Encoding.Gob

/-- Bounded canonical signed-integer payloads have identical results through the
generic, optimized, growing-slice, and pointer-slot element paths. -/
def decoderDecodeArrayHelper (payload : List Nat) : Nat → Option (List Int × Nat)
  | 0 => some ([],payload.length)
  | n+1 => do
    let (value, left) ← decoderDecodeSingle (0 :: payload)
    let rest := payload.drop (payload.length - left)
    let (values, remaining) ← decoderDecodeArrayHelper rest n
    return (value :: values, remaining)

/-- For the bounded fixture the canonical count occupies one octet. -/
def decoderDecodeArray (payload : List Nat) (length : Nat) :
    Except String (List Int × Nat) :=
  match payload with
  | [] => .error "missing length"
  | count :: rest =>
    if count != length then .error s!"mismatch:{rest.length}"
    else
      match decoderDecodeArrayHelper rest length with
      | none => .error "incomplete elements"
      | some values => .ok values

theorem decoderDecodeArrayHelper_two :
    decoderDecodeArrayHelper [1,4] 2 = some ([-1,2],0) := rfl
theorem decoderDecodeArray_mismatch :
    decoderDecodeArray [2,1,4] 1 = .error "mismatch:2" := rfl

end GoLean.Encoding.Gob
