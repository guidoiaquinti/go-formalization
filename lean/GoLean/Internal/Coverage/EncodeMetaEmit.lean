import GoLean.Internal.Coverage.EncodeMetaEmitParts
import GoLean.Internal.Coverage.StringTableWire

namespace GoLean.Internal.Coverage.EncodeMeta

structure Emission where
  bytes : List Nat
  offset : Nat
  checksum : List Nat
  failed : Bool

def emit (builder : Builder) (seekFails : Bool) : Emission :=
  let checksum := digest builder.hashInput
  let table := (StringTable.write builder.table (fun _ data => (data.length, false))).calls.flatten
  let header := [0,0,0,0] ++ ([1, 0, 2].map fun i => (builder.packageIDs[i]?).getD 0).flatMap h32 ++ checksum ++
    [0,0,0,0] ++ h32 builder.table.entries.length ++ h32 builder.functions.length
  let (_, offsets, _) := emitFuncOffsets table.length 44 builder.functions 0 (fun _ => ⟨4,0⟩)
  let unpatched := header ++ offsets.flatten ++ table ++ builder.functions.flatten
  if seekFails then ⟨unpatched, unpatched.length, checksum, true⟩
  else ⟨h32 unpatched.length ++ unpatched.drop 4, 4, checksum, false⟩

theorem emit_checksum (builder : Builder) (seekFails : Bool) :
    (emit builder seekFails).checksum = digest builder.hashInput := by
  cases seekFails <;> rfl

theorem emit_finalOffset (builder : Builder) : (emit builder false).offset = 4 := rfl

end GoLean.Internal.Coverage.EncodeMeta
