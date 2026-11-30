import GoLean.Compiler.TypeFieldMetadata
import GoDiff.Math.Bits.Tuple

open GoLean.Compiler.TypeFieldMetadata

private def sizes : List Nat := [0,1,8,8]
private def wire {a : Type} [ToString a] (value : Option a) : String := (value.map toString).getD "-"

private def state (f : FieldView) : String :=
  s!"{f.identity}:{f.typeId}:{f.name}:{f.offset}:{f.width}:{f.flags.toNat}"

def main : IO Unit := runTuple fun row => do
  let [raw, ty, off, count, capacity, ix, write, tupleAt] := row |
    throw (IO.userError "expected field metadata")
  let bits ← wordInput 8 raw
  let original : FieldView := ⟨0,ty.toNat,"sample",off,sizes[ty.toNat]?.getD 0,bits⟩
  let cs := (List.range count.toNat).map fun i =>
    let ty := (ty.toNat+i)%4
    ⟨i,ty,s!"f{i}",off+Int.ofNat (i*16),sizes[ty]?.getD 0,bits⟩
  let s : FieldsView := ⟨cs,capacity.toNat⟩
  let view := fields s
  let structValue := Aggregate.structureType s
  let tupleValue := Aggregate.tupleType ty.toNat ((ty.toNat+1)%4)
  let resultValue := Aggregate.resultTypes (cs.map FieldView.typeId)
  return String.intercalate "|" [state (copyField original),toString (fieldEnd original),
    toString (isDDD original),toString (nointerface original),
    state (setIsDDD original (write != 0)),state (setNointerface original (write != 0)),
    s!"{view.contents.isEmpty}:{view.capacity}:{String.intercalate "," (view.contents.map (toString ·.identity))}",
    wire ((field s ix.toNat).map FieldView.identity),
    s!"{wire (numFields structValue)}:{wire (numFields resultValue)}",
    s!"{wire (fieldType structValue ix.toNat)}:{wire (fieldType tupleValue tupleAt.toNat)}:{wire (fieldType resultValue ix.toNat)}",
    wire (fieldOff s ix.toNat),wire (fieldName s ix.toNat)]
