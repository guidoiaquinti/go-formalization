import GoLean.Go.Types.AggregateTypes
import GoDiff.Math.Bits.Tuple

open GoLean.Go.Types

private def fault : AggregateFault → String
  | .nilAccess => "nilpanic"
  | .bounds => "bounds"
  | .duplicate => "duplicate"
  | .excessTags => "excess"

private def render (view : α → String) : Except AggregateFault α → String
  | .error e => fault e
  | .ok a => view a

private def idWire (n : Option Nat) := (n.map toString).getD "nil"
private def listWire (ns : List (Option Nat)) := String.intercalate "," (ns.map idWire)
private def bytes (s : List Nat) := String.intercalate "," (s.map toString)
private def optionalFields (s : StructState) :=
  s!"{s.fields.isSome}:{listWire ((s.fields.getD []).map (Option.map StructField.identity))}:{s.tags.isSome}"

private def name (tag : Nat) : List Nat :=
  #[[], [97], [65], [95], [206,177], [206,145], [255,0,97]][tag]!

private def field (id tag pkg : Nat) : Option StructField :=
  if tag == 7 then none else
    let raw := name tag
    let key := if tag == 2 || tag == 5 then raw else
      [if pkg == 2 then 112 else if pkg == 3 then 113 else 95, 46] ++ raw
    some ⟨id, key, tag == 3⟩

private def unpackFields : Nat → Nat → List Int → List (Option StructField) × List Int
  | n+1, i, tag :: pkg :: tail =>
    let (fields, rest) := unpackFields n (i+1) tail
    (field i tag.toNat pkg.toNat :: fields, rest)
  | _, _, raw => ([], raw)

def main : IO Unit := runTuple fun row => do
  let live :: fieldPresent :: tagPresent :: idx :: stop :: n :: raw := row |
    throw (IO.userError "expected aggregate metadata")
  let (fs, tags) := unpackFields n.toNat 10 raw
  let ts := tags.map fun tag => if tag == 0 then [] else if tag == 1 then [255,0] else [120,34]
  let f := if fieldPresent == 0 then none else some fs
  let tags := if tagPresent == 0 then none else some ts
  let vars := fs.map (Option.map StructField.identity)
  let s : Option StructState := if live == 0 then none else some ⟨31, f, tags⟩
  let t : Option TupleState := if live == 0 then none else some ⟨32, vars⟩
  let created := newTuple 32 vars
  return String.intercalate "|" [
    render optionalFields (newStruct 31 f tags), render toString (structNumFields s), render idWire (structField s idx),
    render bytes (structTag s idx), (structUnderlying s).map toString |>.getD "typedNil",
    render listWire (structFields s stop.toNat), render optionalFields (structMarkComplete s),
    (created.map (listWire ∘ TupleState.variables)).getD "nil", toString (tupleLen t), render idWire (tupleAt t idx),
    (tupleUnderlying t).map toString |>.getD "typedNil", listWire (tupleVariables t stop.toNat)]
