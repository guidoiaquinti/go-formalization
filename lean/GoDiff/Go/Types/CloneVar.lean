import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.CloneVar

open GoLean.Go.Types.Clone (PointerView)
open GoLean.Go.Types.CloneVar

def main : IO Unit := runTuple fun row => do
  let identity :: replacement :: cells := row | throw (IO.userError "missing variable profile")
  let source : Option (PointerView VarData) ←
    if identity == 0 then pure none else do
      let oldType :: origin :: metadata := cells | throw (IO.userError "incomplete variable metadata")
      let original := if origin == 0 then none else some origin.toNat
      pure (some ⟨some identity.toNat, ⟨metadata, oldType.toNat, original⟩⟩)
  return match cloneVar source replacement.toNat with
  | none => "nil pointer panic"
  | some copy =>
    let relation := if copy.identity == some identity.toNat then "shared:" else "separate:"
    relation ++ String.intercalate "," ([
      toString copy.value.typeIdentity, toString (copy.value.origin.getD 0)] ++
      copy.value.metadata.map toString)
