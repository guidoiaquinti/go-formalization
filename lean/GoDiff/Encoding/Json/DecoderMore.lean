import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.DecoderMore

open GoLean.Encoding.Json

def main : IO Unit := runTuple fun row => do
  let [kind, failure] := row | throw (IO.userError "expected kind and fallback")
  let failure := if failure == 0 then none else if failure == 1 then some MoreError.eof
    else some MoreError.syntax
  let (more, cached, _) := decoderMore kind.toNat none failure
  let (again, _, _) := decoderMore kind.toNat cached none
  let status := match cached with
    | none => "token"
    | some .eof => "eof"
    | some .syntax => "syntax"
    | some .successfulRead => "unexpected success"
  return s!"{more} {again} {status}"
