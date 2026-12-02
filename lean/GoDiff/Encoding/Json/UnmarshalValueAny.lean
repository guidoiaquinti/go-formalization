import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.UnmarshalValueAny

open GoLean.Encoding.Json

def main : IO Unit := runTuple fun row => do
  let [index, raw] := row | throw (IO.userError "expected input index and raw option")
  let kind : AnyValueKind := match index with
    | 0 => .scalar (.ok .null)
    | 1 => .scalar (.ok (.boolean false))
    | 2 => .scalar (.ok (.boolean true))
    | 3 => .scalar (.ok (.string "cat"))
    | 4 => .scalar (.ok (.string "aβ"))
    | 5 => .scalar (.ok (.number "-0" "-0" false))
    | 6 => .scalar (.ok (.number "125e-2" "1.25" false))
    | 7 => .scalar (.ok (.number "1e400" "+Inf" true))
    | 8 => .object
    | 9 => .array
    | 10 => .scalar (.error "eof")
    | _ => .scalar (.error "syntax")
  let (value, err) := unmarshalValueAny kind (raw == 1) ("object:0", "ok") ("array:0", "ok")
  return s!"{value}|{err}"
