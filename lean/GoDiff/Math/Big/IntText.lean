import GoLean.Math.Big.IntText
import GoDiff.Math.Bits.Tuple

open GoLean.Math.Big.IntText

private def wire (v : Except String Bytes) : String :=
  match v with
  | .error reason => "panic:" ++ reason
  | .ok bytes =>
    let hex := "0123456789abcdef".toList.toArray
    String.ofList (bytes.flatMap fun b => [hex[b/16]!,hex[b%16]!])

def main : IO Unit := runTuple fun row => do
  let n :: nilValue :: base :: raw := row | throw (IO.userError "expected integer formatting metadata")
  let value := if nilValue == 0 then some n else none
  let initial := raw.map Int.toNat
  return String.intercalate "|" ([
    intText value base, intAppend value initial base, intString value,
    appendText value initial, marshalText value, marshalJSON value,
    itoa n.natAbs (n < 0) base, utoa n.natAbs base].map wire)
