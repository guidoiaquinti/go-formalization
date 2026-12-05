import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.ASN1.FieldValues

open GoLean.Encoding.ASN1

private def flag (value : Bool) : Nat := if value then 1 else 0
private def hex (data : List Nat) : String :=
  let digit (n : Nat) := Char.ofNat (if n < 10 then 48+n else 87+n)
  String.ofList (data.flatMap fun b => [digit (b / 16),digit (b % 16)])
private def showOptional (n : Option Int) := (n.map toString).getD "-"

def main : IO Unit := runTuple fun row => do
  match row with
  | 0 :: width :: bytes =>
    let input := String.fromUTF8! ⟨bytes.toArray.map (UInt8.ofNat ∘ Int.toNat)⟩
    let p := parseFieldParameters width.toNat input
    return s!"{flag p.optional},{flag p.explicit},{flag p.application},{flag p.privateTag},{showOptional p.fallback},{showOptional p.tag},{p.stringType},{p.timeType},{flag p.set},{flag p.omitEmpty}"
  | [1,kind,width,value,isOptional,hasDefault,defaultValue] =>
    let (ok,result) := setDefaultValue kind.toNat width.toNat value
      {optional := isOptional == 1, fallback := if hasDefault == 1 then some defaultValue else none}
    return s!"{flag ok},{result}"
  | [2,offset,len,limit] => return toString (flag (invalidLength offset.toNat len.toNat limit.toNat))
  | 3 :: bytes => return hex (stripTagAndLength (bytes.map Int.toNat))
  | 4 :: bytes =>
    match parseObjectIdentifier (bytes.map Int.toNat) with
    | .ok arcs => return String.intercalate "." (arcs.map toString)
    | .error msg => throw (IO.userError msg)
  | _ => throw (IO.userError "incomplete field value profile")
