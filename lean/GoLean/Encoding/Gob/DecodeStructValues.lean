import GoLean.Encoding.Gob.DecodeHelpers

namespace GoLean.Encoding.Gob

private def fields : Nat → Nat → List Nat → Option (List (Nat × Int) × Nat)
  | 0, _, _ => none
  | _+1, _, 0 :: rest => some ([],rest.length)
  | fuel+1, next, delta :: rest => do
    let field := next + delta - 1
    if field ≥ 3 then none
    else
      let (value, left) ← decoderDecodeSingle (0 :: rest)
      let (tail, remaining) ← fields fuel (field+1) (rest.drop (rest.length-left))
      return ((field,value) :: tail, remaining)
  | _, _, [] => none

structure StructResult where
  a : Option Int
  b : Int
  remaining : Nat

/-- Concrete three-field signed-integer wire shape, with its middle field ignored. -/
def decoderDecodeStruct (payload : List Nat) (priorA : Option Int) (priorB : Int) :
    Option StructResult := do
  let (entries, remaining) ← fields 4 0 payload
  let a := (entries.find? (fun field => field.1 == 0)).map Prod.snd
  let b := (entries.find? (fun field => field.1 == 2)).map Prod.snd
  return ⟨a.orElse (fun _ => priorA),b.getD priorB,remaining⟩

/-- Discard on canonical bounded struct or signed singleton payloads. -/
def decoderDecodeIgnoredValue (payload : List Nat) (isStruct : Bool) : Option Nat :=
  if isStruct then (fields 4 0 payload).map Prod.snd
  else (decoderDecodeSingle payload).map Prod.snd

theorem decoderDecodeStruct_empty :
    decoderDecodeStruct [0] (some 2) 3 = some ⟨some 2,3,0⟩ := rfl
theorem decoderDecodeIgnoredValue_single :
    decoderDecodeIgnoredValue [0,2] false = some 0 := rfl

end GoLean.Encoding.Gob
