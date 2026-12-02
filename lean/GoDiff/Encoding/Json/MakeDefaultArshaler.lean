import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.MakeDefaultArshaler

open GoLean.Encoding.Json

def main : IO Unit := runTuple fun row => do
  let [index] := row | throw (IO.userError "expected reflection fixture index")
  let kind : DefaultArshalerKind := match index with
    | 1 => .bool
    | 2 | 3 | 4 | 5 | 6 => .signed
    | 7 | 8 | 9 | 10 | 11 | 12 => .unsigned
    | 13 | 14 => .float
    | 17 => .array false
    | 20 => .interface
    | 21 => .map
    | 22 => .pointer
    | 23 => .slice false
    | 24 => .string
    | 25 => .struct
    | 27 | 29 => .slice true
    | 28 | 30 => .array true
    | _ => .unsupported
  return match makeDefaultArshaler kind with
    | .bool => "true"
    | .string => "\"plain\""
    | .signed => "-7"
    | .unsigned => "7"
    | .float => "1.25"
    | .map => "{\"key\":true}"
    | .struct => "{\"Field\":true}"
    | .slice | .array => "[5]"
    | .byteSlice | .byteArray => if index >= 29 then "[5]" else "\"BQ==\""
    | .pointer => "11"
    | .interface => "false"
    | .invalid => "invalid"
