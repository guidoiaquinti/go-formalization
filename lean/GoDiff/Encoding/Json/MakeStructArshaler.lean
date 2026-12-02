import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.MakeStructArshaler

open GoLean.Encoding.Json

def main : IO Unit := runTuple fun row => do
  let [dense, zero, legacy, allow, custom, fallback] := row |
    throw (IO.userError "expected struct arshaler fixture")
  let sparse := dense == 0
  let text := if custom == 1 then "null" else if custom == 2 then "\"x\""
    else if sparse then "\"\"" else "\"abc\""
  let fields : List StructMarshalMember := [
    ⟨"n", if sparse then "0" else "3", sparse, sparse, false, false, true⟩,
    ⟨"z", if sparse then "0" else "4", sparse, sparse, false, true, false⟩,
    ⟨"text", text, sparse, sparse, custom == 1 || (custom == 0 && sparse), false, true⟩
  ]
  let extra := if fallback == 1 then [("n", "9"), ("x", "2")] else []
  let (members, duplicate) := makeStructArshaler (zero == 1) (legacy == 1) (allow == 1) fields extra
  let body := String.intercalate "," (members.map fun (name, token) => s!"\"{name}\":{token}")
  return "{" ++ body ++ (if duplicate then "|duplicate" else "}|ok")
