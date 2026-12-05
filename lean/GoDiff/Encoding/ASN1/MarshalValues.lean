import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.ASN1.MarshalValues

open GoLean.Encoding.ASN1

private def parameterText : Nat → String
  | 1 => "optional" | 2 => "optional,default:7" | 3 => "omitempty"
  | 4 => "tag:3" | 5 => "explicit,tag:31" | 6 => "application,tag:9"
  | 7 => "private,explicit,tag:4" | 8 => "set" | 9 => "utf8"
  | 10 => "ia5" | 11 => "printable" | 12 => "numeric" | _ => ""

private def hex (data : List Nat) : String :=
  let digit (n : Nat) := Char.ofNat (if n < 10 then 48+n else 87+n)
  String.ofList (data.flatMap fun b => [digit (b / 16),digit (b % 16)])

private def readEncoding : Except String (List Nat) → IO (List Nat)
  | .ok value => pure value
  | .error message => throw (IO.userError message)

def main : IO Unit := runTuple fun row => do
  let width :: code :: mode :: number :: data := row | throw (IO.userError "incomplete marshal profile")
  let octets := data.map Int.toNat
  let value := match code with
    | 0 => MarshalValue.boolean (number == 1)
    | 1 => .integer number
    | 2 => .bytes octets
    | 3 => .string octets
    | 4 => .bitString ⟨octets,octets.length*8-number.toNat⟩
    | 5 => .identifier octets
    | 6 => .sequence data
    | _ => .record number octets
  let text := parameterText mode.toNat
  let p := parseFieldParameters width.toNat text
  let body ← readEncoding (makeBody value p)
  let field ← readEncoding (makeField value p)
  let default ← readEncoding (marshal width.toNat value)
  let explicit ← readEncoding (marshalWithParams width.toNat value text)
  return s!"{hex body}|{hex field}|{hex default}|{hex explicit}"
