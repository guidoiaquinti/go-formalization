import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.UnifierString

open GoLean.Go.Types.UnifierString

private def name (n : Int) : String :=
  match n with
  | 0 => "Z"
  | 1 => "A"
  | 2 => "型"
  | _ => "A"

private def inferred (n : Int) : Option String :=
  match n with
  | 0 => none
  | 1 => some "int"
  | 2 => some "string"
  | 3 => some "[]bool"
  | 4 => some "example.org/dep.値"
  | _ => some "A"

private def decode : List Int → IO (List Binding)
  | [] => pure []
  | id :: ty :: rest =>
    return ⟨id.toNat, name id, inferred ty⟩ :: (← decode rest)
  | _ => throw (IO.userError "incomplete binding")

def main : IO Unit := runTuple fun row => do
  let bindings ← decode (row.drop 1)
  return String.intercalate "," ((render bindings).toUTF8.data.toList.map (toString ∘ UInt8.toNat))
