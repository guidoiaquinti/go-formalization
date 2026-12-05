import GoDiff.Math.Bits.Tuple
import GoLean.Reflect.TypeFields

open GoLean.Reflect.TypeFields

private def fieldsText (fields : List Nat) : String :=
  String.intercalate "," (fields.map toString)

def main : IO Unit := runTuple fun row => do
  let result ← match row with
    | 0 :: points =>
      pure (typeFields (.nonstruct (String.ofList (points.map fun p => Char.ofNat p.toNat))) 0 0)
    | 1 :: first :: second :: fields =>
      pure (typeFields (.struct (fields.map Int.toNat)) first.toNat second.toNat)
    | _ => throw (IO.userError "expected struct fields or rejected type name")
  return match result with
    | .error msg => "!" ++ msg
    | .ok (first, second) => s!"|{fieldsText first}|{fieldsText second}"
