import GoLean.Encoding.Json.LegacyNumber
import GoDiff.Math.Bits.Tuple

open GoLean.Encoding.Json.LegacyNumber

private def bytes (ls : List Nat) : String := String.intercalate "," (ls.map toString)
private def ascii (s : String) : List Nat := s.toUTF8.data.toList.map UInt8.toNat

def main : IO Unit := runTuple fun row => do
  let op :: flag :: loc :: rest := row | throw (IO.userError "expected Number row")
  let input ← rest.mapM fun i => (·.toNat) <$> wordInput 8 i
  let container := if loc == 0 then 0 else 123
  let index := if loc == 2 then 1 else 0
  let stringify := flag%2 == 1
  let legacy := flag ≥ 2
  match op with
  | 0 =>
    let (binary,fe) := float64 input
    let (integer,ie) := int64 input
    let floatError := fe.map fun (data,err) =>
      (match err with | .syntax => "syntax" | .range => "range" | .ok => "none") ++
        ":ParseFloat:" ++ bytes data
    let intError := ie.map fun err =>
      (match err.err with | .syntax => "syntax" | .range => "range" | _ => "other") ++
        ":" ++ String.fromUTF8! (ByteArray.mk err.func.toArray) ++ ":" ++
        bytes (err.num.map UInt8.toNat)
    return s!"{binary}|{floatError.getD "none"}|{integer}|{intError.getD "none"}"
  | 1 =>
    match marshalJSONTo input stringify container index with
    | .ok value => return "ok|" ++ bytes value
    | .error err => return "error|" ++ bytes err
  | _ =>
    let incoming := if op == 3 then Incoming.error (ascii "EOF") else Incoming.value input
    let before := [49,49]
    match unmarshalJSONFrom before incoming stringify legacy container index with
    | .ok value => return "ok|" ++ bytes value
    | .error (.semantic k raw invalidNumber) => return s!"semantic|{k}|{bytes raw}|{invalidNumber}|{bytes before}"
    | .error (.read reason) => return "read|" ++ bytes reason ++ "|" ++ bytes before
