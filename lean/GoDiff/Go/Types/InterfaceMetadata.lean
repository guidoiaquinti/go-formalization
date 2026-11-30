import GoLean.Go.Types.InterfaceMetadata
import GoDiff.Math.Bits.Tuple

open GoLean.Go.Types.InterfaceMetadata

private def methodName (n : Nat) : String :=
  match n with | 1 => "Zulu" | 2 => "Alpha" | _ => "Mu"

private def link (n : Nat) : EmbeddedLink :=
  ⟨n, match n with | 1 | 4 => some 1 | 2 => some 2 | _ => none⟩

private def wire (xs : List Nat) : String :=
  String.intercalate "," (xs.map toString)

def main : IO Unit := runTuple fun row => do
  let old :: mask :: quota :: mark :: n :: raw := row
    | throw (IO.userError "expected interface fixture")
  let methods := (raw.take n.toNat).map (fun a =>
    (⟨a.toNat, methodName a.toNat, if mask.toNat.testBit (a.toNat-1) then 3 else 0⟩ : Method))
  let ids := (raw.drop n.toNat).map Int.toNat
  let view := if old != 0 then newInterface methods ids else newInterfaceType methods (ids.map link)
  let mc := interfaceNumExplicitMethods view
  let ec := interfaceNumEmbeddeds view
  let selectedMethod := interfaceExplicitMethod view (quota.toNat % mc)
  let selectedEmbedded := interfaceEmbeddedType view (quota.toNat % ec)
  let named := interfaceEmbedded view (quota.toNat % ec)
  let before := interfaceIsImplicit view
  let after := interfaceIsImplicit (if mark != 0 && view.identity != 1 then interfaceMarkImplicit view else view)
  let methodSequence := (interfaceExplicitMethods view quota.toNat).map (·.identity)
  let embedSequence := (interfaceEmbeddedTypes view quota.toNat).map (·.identity)
  return s!"{view.identity}:{interfaceUnderlying view}:{before}:{after}|{mc}:{(selectedMethod.map (·.identity)).getD 0}:{wire methodSequence}:{wire (view.methods.map (·.identity))}:{wire (view.methods.map (·.receiver))}|{ec}:{(selectedEmbedded.map (·.identity)).getD 0}:{named.getD 0}:{wire embedSequence}"
