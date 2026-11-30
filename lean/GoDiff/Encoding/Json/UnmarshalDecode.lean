import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.UnmarshalDecode

open GoLean.Encoding.Json

def main : IO Unit := runTuple fun row => do
  let [fixture] := row | throw (IO.userError "expected UnmarshalDecode fixture")
  let joined : Option DecodeOptions :=
    if fixture == 0 then none
    else some { duplicates := fixture == 2 || fixture == 4
                invalidUTF8 := fixture == 3 || fixture == 4
                legacy := fixture == 5
                caseInsensitive := fixture == 1 }
  let decode (opts : DecodeOptions) (previous : Nat) : Nat × Option String :=
    if fixture >= 5 then (previous, some "type")
    else (if opts.caseInsensitive then 7 else previous, none)
  let (restored, value, err) := unmarshalDecode {} joined
    (fixture >= 2 && fixture <= 4) 0 decode (fun _ => "legacy type")
  return s!"{err.getD "ok"} {value} {restored.caseInsensitive}"
