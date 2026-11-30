import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.MarshalEncode

open GoLean.Encoding.Json

def main : IO Unit := runTuple fun row => do
  let [fixture] := row | throw (IO.userError "expected MarshalEncode fixture")
  let joined : Option EncodeOptions :=
    if fixture == 0 then none
    else some { duplicates := fixture == 2 || fixture == 5
                invalidUTF8 := fixture == 3 || fixture == 5
                changesWhitespace := fixture == 4 || fixture == 5
                legacy := fixture == 6
                escapeHTML := fixture == 1 }
  let encode (opts : EncodeOptions) (out : String) : String × Option String :=
    if fixture >= 6 then (out, some "type")
    else (out ++ if opts.escapeHTML then "escaped" else "raw", none)
  let (restored, bytes, err) := marshalEncode {} joined
    (fixture == 2 || fixture == 3 || fixture == 5) "" encode (fun _ => "legacy type")
  return s!"{err.getD "ok"}|{bytes}|{restored.escapeHTML}"
