import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Gob.ArrayTypeString

open GoLean.Encoding.Gob

private def renderSeen (seen : ArraySeen) : String :=
  String.intercalate "" ((List.range 4).map fun key =>
    match seen key with
    | none => "0"
    | some false => "1"
    | some true => "2")

def main : IO Unit := runTuple fun row => do
  let kind :: rest := row | throw (IO.userError "expected array fixture")
  let (outer, inner, tail) : ArrayDescriptor × ArrayDescriptor × List ArrayDescriptor :=
    if kind = 0 then
      (⟨0, "gobSafeArrayOuter", 3⟩, ⟨1, "gobSafeArrayInner", 2⟩, [])
    else if kind = 1 then
      (⟨0, "gobSafeArrayCycleOuter", 3⟩, ⟨1, "gobSafeArrayCycle", 2⟩,
        [⟨1, "gobSafeArrayCycle", 2⟩])
    else if kind = 3 then
      let outer : ArrayDescriptor := ⟨0, "reviewGobSeenOuter", 3⟩
      (outer, ⟨1, "reviewGobSeenInner", 2⟩, [outer])
    else (⟨0, "gobSafeArrayAnonymousOuter", 3⟩, ⟨1, "", 2⟩, [])
  let map : Option ArraySeen ← match rest with
    | [-1] => pure none
    | [a, b, c, d] => pure (some fun key =>
      match [a, b, c, d][key]? with
      | some 1 => some false
      | some 2 => some true
      | _ => none)
    | _ => throw (IO.userError "expected nil map or four seen entries")
  match arrayTypeSafeString outer (inner :: tail) "int" map with
  | .error () => return "panic"
  | .ok (text, after) =>
    match arrayTypeSafeString outer (inner :: tail) "int" (some after) with
    | .error () => throw (IO.userError "unexpected second-call panic")
    | .ok (again, final) => return s!"{text};{renderSeen after};{again};{renderSeen final}"
