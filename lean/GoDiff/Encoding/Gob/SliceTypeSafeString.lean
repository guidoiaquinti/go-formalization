import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Gob.SliceTypeSafeString

open GoLean.Encoding.Gob

private def renderSeen (seen : SliceSeen) : String :=
  String.intercalate "" ((List.range 4).map fun key =>
    match seen key with
    | none => "0"
    | some false => "1"
    | some true => "2")

def main : IO Unit := runTuple fun row => do
  let kind :: rest := row | throw (IO.userError "expected slice fixture")
  let (outer, inner, tail) : SliceDescriptor × SliceDescriptor × List SliceDescriptor :=
    if kind = 0 then
      (⟨0, "gobSafeSliceOuter"⟩, ⟨1, "gobSafeSliceInner"⟩, [])
    else if kind = 1 then
      (⟨0, "gobSafeSliceCycleOuter"⟩, ⟨1, "gobSafeSliceCycle"⟩,
        [⟨1, "gobSafeSliceCycle"⟩])
    else (⟨0, "gobSafeSliceAnonymousOuter"⟩, ⟨1, ""⟩, [])
  let map : Option SliceSeen ← match rest with
    | [-1] => pure none
    | [a, b, c, d] => pure (some fun key =>
      match [a, b, c, d][key]? with
      | some 1 => some false
      | some 2 => some true
      | _ => none)
    | _ => throw (IO.userError "expected nil map or four seen entries")
  match sliceTypeSafeString outer (inner :: tail) "int" map with
  | .error () => return "panic"
  | .ok (text, after) =>
    match sliceTypeSafeString outer (inner :: tail) "int" (some after) with
    | .error () => throw (IO.userError "unexpected second-call panic")
    | .ok (again, final) => return s!"{text};{renderSeen after};{again};{renderSeen final}"
