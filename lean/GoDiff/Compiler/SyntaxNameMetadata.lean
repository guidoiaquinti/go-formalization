import GoLean.Compiler.SyntaxNameMetadata
import GoDiff.Math.Bits.Tuple

open GoLean.Compiler.SyntaxNameMetadata

private def wireInfo (info : TypeInfo) : String :=
  s!"{info.typ}:{info.value}:{info.flags.toNat}"

private def wireName (n : Metadata) : String :=
  s!"{n.position}:{String.intercalate "," (n.name.map toString)}:{wireInfo n.info}"

def main : IO Unit := runTuple fun row => do
  let pos :: next :: typ :: value :: flags :: raw := row
    | throw (IO.userError "expected position and syntax metadata")
  let n := newName pos.toNat (raw.map Int.toNat)
  let info : TypeInfo := ⟨typ.toNat, value.toNat, ← wordInput 16 flags⟩
  let updated := setTypeInfo n info
  return String.intercalate "/" [wireName n, toString (nodePos n), wireName updated,
    wireInfo (getTypeInfo updated), wireName (nodeSetPos updated next.toNat)]
