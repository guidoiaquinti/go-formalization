import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.UnmarshalObjectAny

open GoLean.Encoding.Json

def main : IO Unit := runTuple fun row => do
  let [index, legacy] := row | throw (IO.userError "expected input index and legacy flag")
  let opening := if index == 0 then .error "eof" else .ok ()
  let entries : List (Except String (String × String × AnyArrayError)) := match index with
    | 2 => [.ok ("a", "true", .none), .ok ("b", "nil", .none)]
    | 3 | 4 => [.ok ("a", "nil", .none), .ok ("a", "true", .none)]
    | 5 => [.ok ("a", "+Inf", .semantic "/a"), .ok ("b", "-Inf", .semantic "/b")]
    | 6 => [.ok ("a", "+Inf", .semantic "/a"), .ok ("b", "nil", .fatal "syntax")]
    | 7 => [.error "unexpected-eof"]
    | _ => []
  let (fields, err) := unmarshalObjectAny opening (legacy == 1) entries .none
  let payload := match fields with
    | none => "nil-map"
    | some fields => "{" ++ String.intercalate "," (fields.map fun (name, value) =>
        name ++ "=" ++ value) ++ "}"
  return payload ++ "|" ++ err.describe
