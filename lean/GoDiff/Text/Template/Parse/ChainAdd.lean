import GoDiff.Math.Bits.Tuple
import GoLean.Text.Template.Parse.ChainAdd

open GoLean.Text.Template.Parse

private def fieldsFromRow : Nat → List Int → IO (List (List Nat) × List Nat)
  | 0, row => pure ([], row.map Int.toNat)
  | count + 1, size :: row => do
    let field := (row.take size.toNat).map Int.toNat
    let (fields, fieldToAdd) ← fieldsFromRow count (row.drop size.toNat)
    return (field :: fields, fieldToAdd)
  | _ + 1, [] => throw (IO.userError "missing field length")

def main : IO Unit := runTuple fun row => do
  let present :: count :: rest := row | throw (IO.userError "expected receiver and field count")
  let (fields, field) ← fieldsFromRow count.toNat rest
  let receiver := if present == 0 then none else some fields
  let (outcome, final) := match chainAdd receiver field with
    | .error .noDot => ("no dot in field", fields)
    | .error .emptyField => ("empty field", fields)
    | .error .nilReceiver => ("nil receiver", fields)
    | .ok result => ("ok", result)
  let encoded := final.map fun bytes =>
    toString bytes.length ++ ":" ++ String.intercalate "," (bytes.map toString)
  return String.intercalate "|" (outcome :: encoded)
