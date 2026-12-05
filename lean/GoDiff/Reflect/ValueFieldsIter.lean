import GoDiff.Math.Bits.Tuple
import GoLean.Reflect.ValueFieldsIter

open GoLean.Reflect.ValueFieldsIter

private def fieldText (f : Field) : String :=
  s!"{f.name}:{f.tag}:{f.embedded}:{f.kind}:{f.exported}:{f.addressable}:{f.addressable && f.exported}:{f.payload}"

private def fixture (shape : Nat) (addressable mutate : Bool) (n : Int) : IO Receiver := do
  let addressable := addressable && shape ≥ 3
  let last := n + 4 + if addressable && mutate then 10 else 0
  match shape with
  | 0 => pure .invalid
  | 1 => pure (.other "int")
  | 2 => pure (.other "*main.sample")
  | 3 => pure (.struct [])
  | 4 => pure (.struct [⟨"X", "", false, "int", true, addressable, n⟩,
      ⟨"Y", "", false, "int", true, addressable, n+1⟩])
  | 5 => pure (.struct [
      ⟨"First", "db:\"first\"", false, "int", true, addressable, n⟩,
      ⟨"Embed", "", true, "struct", true, addressable, n+1⟩,
      ⟨"hidden", "", false, "int", false, addressable, n+2⟩,
      ⟨"Last", "", false, "int", true, addressable, last⟩])
  | _ => throw (IO.userError "unknown fixture")

def main : IO Unit := runTuple fun row => do
  let [shape, addressable, mutate, budget, n] := row |
    throw (IO.userError "expected receiver, addressability, mutation, budget and value")
  let receiver ← fixture shape.toNat (addressable == 1) (mutate == 1) n
  return match valueFields receiver budget.toNat with
    | .error msg => "!" ++ msg
    | .ok fields => "|" ++ String.intercalate ";" (fields.map fieldText)
