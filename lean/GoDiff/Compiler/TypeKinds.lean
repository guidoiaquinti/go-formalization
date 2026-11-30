import GoLean.Compiler.TypeKinds
import GoDiff.Math.Bits.Tuple

open GoLean.Compiler.TypeKinds

def main : IO Unit := runTuple fun row => do
  let [code, identity, wanted, direction] := row |
    throw (IO.userError "expected stored kind, identity, requested kind and channel direction")
  let t : KindView := ⟨code.toNat,identity.toNat⟩
  let present := if code < 0 then none else some t
  let predicates := if present.isNone then List.replicate 9 "-" else
    toString (typeKind t) :: ([typeIsBoolean t, typeIsInteger t, typeIsSigned t,
      typeIsUnsigned t, typeIsFloat t, typeIsComplex t, typeIsScalar t, typeIsUintptr t].map toString)
  return String.intercalate "|" (toString (typeIsKind present wanted.toNat) :: predicates ++
    [toString (channelCanRecv direction.toNat), toString (channelCanSend direction.toNat)])
