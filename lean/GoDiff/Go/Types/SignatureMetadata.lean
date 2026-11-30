import GoLean.Go.Types.SignatureMetadata
import GoDiff.Math.Bits.Tuple

open GoLean.Go.Types.SignatureMetadata

private def field (id : Nat) (present : Int) : Option Nat :=
  if present == 0 then none else some id

private def renderField (v : Option (Option Nat)) : String :=
  match v with
  | none => "panic"
  | some none => "nil"
  | some (some id) => toString id

private def renderType : SignatureType → String
  | .signature none => "signature:nil"
  | .signature (some id) => s!"signature:{id}"

def main : IO Unit := runTuple fun row => do
  match row with
  | [present, r, p, rp, a, z, v] =>
    let s : Option Signature := if present == 0 then none else
      some ⟨7, field 1 r, field 2 p, field 3 rp, field 4 a, field 5 z, v != 0⟩
    let fields := [recv s, typeParams s, recvTypeParams s, params s, results s].map renderField
    return String.intercalate "|" (fields ++ [(variadic s).map toString |>.getD "panic", renderType (underlying s)])
  | _ => throw (IO.userError "invalid signature metadata fixture")
