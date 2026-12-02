import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.MarshalEmbeddedFallbackAll

open GoLean.Encoding.Json

def main : IO Unit := runTuple fun row => do
  let [index, check] := row | throw (IO.userError "expected embedded fallback fixture")
  let member := fun name value => EmbeddedFallbackMember.mk name ("\"" ++ name ++ "\"") value
  let source : EmbeddedFallbackSource := match index with
    | 2 => .raw [member "z" (.ok "1"), member "b" (.ok "2")] "ok"
    | 3 => .raw [member "a" (.ok "2")] "ok"
    | 4 => .invalidRoot "object"
    | 5 => .raw [member "z" (.ok "1")] "raw"
    | 6 => .raw [member "z" (.error "raw")] "ok"
    | 8 => .map [member "z" (.ok "1"), member "b" (.ok "2")]
    | 9 => .map [member "z" (.ok "1"), member "a" (.ok "2")]
    | _ => .absent
  let (out, status) := marshalEmbeddedFallbackAll "{\"a\":0" ["a"] (check == 1) true source
  return out ++ "|" ++ status
