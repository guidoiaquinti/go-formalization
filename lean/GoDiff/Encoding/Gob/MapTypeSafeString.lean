import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Gob.MapTypeSafeString

open GoLean.Encoding.Gob

private def renderMap (seen : MapDisplaySeen) : String :=
  String.intercalate "" (([0, 1, 2, 4] : List Nat).map fun key =>
    match seen key with
    | none => "0"
    | some false => "1"
    | some true => "2")

def main : IO Unit := runTuple fun row => do
  let names :: rootKey :: rootElem :: childKey :: childElem :: states := row
    | throw (IO.userError "expected two map descriptors")
  let (rootName, childName) := if names = 0 then ("Root", "Child")
    else if names = 1 then ("同", "同") else ("", "")
  let table : List MapDisplayDescriptor :=
    [.map rootName rootKey.toNat rootElem.toNat, .map childName childKey.toNat childElem.toNat,
      .leaf "int", .leaf "string"]
  let seen : Option MapDisplaySeen ← match states with
    | [-1] => pure none
    | [a, b, c, d] => pure (some fun key =>
      match [a, b, c, 0, d][key]? with
      | some 1 => some false
      | some 2 => some true
      | _ => none)
    | _ => throw (IO.userError "expected nil map or four seen entries")
  match mapTypeSafeString table 0 seen with
  | .error () => return "panic"
  | .ok none => throw (IO.userError "unresolved descriptor graph")
  | .ok (some (text, after)) =>
    match mapTypeSafeString table 0 (some after) with
    | .ok (some (again, final)) => return s!"{text};{renderMap after};{again};{renderMap final}"
    | _ => throw (IO.userError "unexpected second-call failure")
