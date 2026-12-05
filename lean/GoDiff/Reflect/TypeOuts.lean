import GoDiff.Math.Bits.Tuple
import GoLean.Reflect.TypeOuts

open GoLean.Reflect.TypeOuts

private def showIdentities (values : List Nat) : String :=
  String.intercalate "," (values.map toString)

private def takeScripts : Nat → List Int → IO (List (List Bool) × List Int)
  | 0, data => pure ([], data)
  | count + 1, data => do
    let size :: rest := data | throw (IO.userError "missing callback script size")
    let (others, inputs) ← takeScripts count (rest.drop size.toNat)
    return ((rest.take size.toNat).map (· == 1) :: others, inputs)

def main : IO Unit := runTuple fun row => do
  let result ← match row with
    | 1 :: count :: data =>
      let (scripts, outputs) ← takeScripts count.toNat data
      pure (typeOuts (.function (outputs.map Int.toNat)) scripts)
    | 0 :: points =>
      pure (typeOuts (.other (String.ofList (points.map fun point => Char.ofNat point.toNat))) [])
    | _ => throw (IO.userError "expected function profiles or nonfunction type name")
  return match result with
    | .error message => "!" ++ message
    | .ok traversals => String.intercalate "|" ("" :: traversals.map showIdentities)
