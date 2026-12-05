import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.ASN1.Metadata
import GoLean.Encoding.ASN1.StringEncoders

open GoLean.Encoding.ASN1

private def str (bytes : List Int) : String :=
  String.fromUTF8! ⟨bytes.toArray.map (UInt8.ofNat ∘ Int.toNat)⟩
private def hex (value : String) : String :=
  let digit (n : Nat) := Char.ofNat (if n < 10 then 48+n else 87+n)
  String.ofList (value.toUTF8.data.toList.flatMap fun b => [digit (b.toNat/16), digit (b.toNat%16)])
private def flag (value : Bool) : Nat := if value then 1 else 0

def main : IO Unit := runTuple fun row => do
  match row with
  | 0 :: msg => return s!"{hex (structuralErrorError (str msg))} {hex (syntaxErrorError (str msg))}"
  | 1 :: mode :: label =>
    let ty := if mode = 0 then none else some (mode == 2,str label)
    return hex (invalidUnmarshalErrorError ty)
  | [2,b] => return toString (flag (isNumeric b.toNat))
  | [3,k] => return toString (flag (canHaveDefaultValue k.toNat))
  | 4 :: special :: kind :: elem :: label =>
    let (all,tag,compound,ok) := getUniversalType ⟨special.toNat,kind.toNat,elem.toNat,str label⟩
    return s!"{flag all} {tag} {flag compound} {flag ok}"
  | _ => throw (IO.userError "incomplete ASN.1 metadata profile")
