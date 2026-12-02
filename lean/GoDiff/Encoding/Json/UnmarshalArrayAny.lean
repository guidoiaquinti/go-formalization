import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.UnmarshalArrayAny

open GoLean.Encoding.Json

def main : IO Unit := runTuple fun row => do
  let [index, legacy] := row | throw (IO.userError "expected input index and legacy flag")
  let opening := if index == 0 then .error "eof" else .ok ()
  let elements : List (String × AnyArrayError) := match index with
    | 2 => [("true", .none), ("nil", .none)]
    | 3 => [("+Inf", .semantic "/0"), ("false", .none), ("-Inf", .semantic "/2")]
    | 4 => [("+Inf", .semantic "/0"), ("nil", .fatal "syntax")]
    | 5 => [("true", .none), ("nil", .fatal "unexpected-eof")]
    | _ => []
  let (values, err) := unmarshalArrayAny opening (legacy == 1) elements .none
  let payload := match values with
    | none => "nil-slice"
    | some values => "[" ++ String.intercalate "," values ++ "]"
  return payload ++ "|" ++ err.describe
