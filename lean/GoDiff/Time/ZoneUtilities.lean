import GoLean.Time.ZoneUtilities
import GoDiff.Math.Bits.Tuple

open GoLean.Time

private def specimen (id : Int) : List Nat :=
  match id with
  | 0 => []
  | 1 => [65]
  | 2 => [65,0,66]
  | 3 => [255,65]
  | _ => [85,84,67]

private def entries : List Int → List LookupZone
  | id :: offset :: dst :: rest => ⟨specimen id,offset,dst != 0⟩ :: entries rest
  | _ => []

private def fieldWire (field : ErrorField) : String :=
  let bytes := String.intercalate "," (field.bytes.map toString)
  s!"{bytes}:{field.copied}"

def main : IO Unit := runTuple fun row => do
  let name :: offset :: dst :: layout :: val :: layoutElem :: valueElem :: msg :: rest := row |
    throw (IO.userError "expected zone query and parse error fields")
  let result := findZone (entries rest) (specimen name) offset (dst != 0)
  let e := newParseError (specimen layout) (specimen val) (specimen layoutElem) (specimen valueElem) (specimen msg)
  return String.intercalate "|" ([toString result] ++
    [e.layout,e.value,e.layoutElem,e.valueElem,e.message].map fieldWire)
