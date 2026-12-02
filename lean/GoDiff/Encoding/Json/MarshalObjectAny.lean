import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.MarshalObjectAny

open GoLean.Encoding.Json

def main : IO Unit := runTuple fun row => do
  let [index, nilAsNull] := row | throw (IO.userError "expected object fixture")
  let members : Option (List AnyObjectMember) := match index with
    | 0 => none
    | 1 => some []
    | 2 => some [⟨"a", "\"a\"", .ok "null"⟩]
    | 3 => some [⟨"z", "\"z\"", .ok "null"⟩, ⟨"a", "\"a\"", .ok "true"⟩,
        ⟨"A", "\"A\"", .ok "false"⟩]
    | _ => some [⟨"z", "\"z\"", .ok "17"⟩, ⟨"b", "\"b\"", .error "type"⟩,
        ⟨"a", "\"a\"", .ok "true"⟩]
  let (bytes, err) := marshalObjectAny members (nilAsNull == 1) true
  return bytes ++ "|" ++ err.getD "ok"
