import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.TypedArshalersLookup

open GoLean.Encoding.Json

def main : IO Unit := runTuple fun row => do
  let [nilTable, first, second, third] := row | throw (IO.userError "expected lookup fixture")
  let code := fun (i : Nat) => (#[first, second, third][i]! : Int)
  let source : CastMetadata.Shape := {identity := 1}
  let candidates : Option (List TypedLookupCandidate) := if nilTable == 1 then none else
    some (List.range 3 |>.map fun i =>
      ⟨{identity := if code i == 0 then 2 else 1}, i, decide ((3 : Int) ≤ code i)⟩)
  let result := fun (i : Nat) =>
    if code i == 3 then none else some (code i != 2 && code i != 5)
  let (cold, coldDefault, coldFound, cache) :=
    typedArshalersLookup source 3 candidates .cold
  let (warm, warmDefault, warmFound, _) :=
    typedArshalersLookup source 4 candidates cache
  let format := fun callbacks fallback (found : Bool) =>
    let (trace, ok) := invokeTypedCallbacks result fallback callbacks
    s!"{found}:{String.intercalate "" (trace.map toString)}:{ok}"
  return format cold coldDefault coldFound ++ "|" ++ format warm warmDefault warmFound
