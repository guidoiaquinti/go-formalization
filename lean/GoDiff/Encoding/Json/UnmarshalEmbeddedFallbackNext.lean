import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.UnmarshalEmbeddedFallbackNext

open GoLean.Encoding.Json

private def bytes (s : String) : List Nat := s.toUTF8.data.toList.map UInt8.toNat

def main : IO Unit := runTuple fun row => do
  let [kind, state, input] := row | throw (IO.userError "expected fallback destination profile")
  let dest : EmbeddedFallbackDestination :=
    if kind == 0 then .raw (bytes #["", "", "{} \t", "{\"z\":7} \t", "[] \t", "{\"z\":7,}"][state.toNat]!)
    else .map (if state == 0 then [] else if state == 1 then [("z", 8)] else [("a", 7), ("z", 8)])
  let readValue : Except String (List Nat) := if input == 0 then .ok [49] else .error "syntax"
  let decode : Int → Int × String := fun old =>
    if input == 0 then (1, "ok") else if input == 2 then (0, "ok") else (old, "type")
  let (result, status) := unmarshalEmbeddedFallbackNext dest (bytes "\"\\u0061\"") "a" readValue decode
  let payload := match result with
    | .raw raw => String.fromUTF8! ⟨(raw.map UInt8.ofNat).toArray⟩
    | .map entries => "{" ++ String.intercalate "," (entries.map fun (k, v) => s!"{k}:{v}") ++ "}"
  return payload ++ "|" ++ status
