import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.StringPool

open GoLean.Encoding.Json.StringPool

private def receipt (s : Slice) : String :=
  let nonzero := s.backing.zipIdx.filterMap fun (value, index) =>
    if value == 0 then none else some s!"{index}:{value}"
  s!"{s.isNil}:{s.length}:{s.backing.length}:" ++ String.intercalate "," nonzero

def main : IO Unit := runTuple fun row => do
  let [capacity, length, need, cold, nilSlice, tag] := row |
    throw (IO.userError "expected string-pool fixture")
  let backing := (List.range capacity.toNat).map fun i =>
    if (i + tag.toNat) % 5 == 0 then (i % 17) + 1 else 0
  let s : Slice := ⟨nilSlice != 0, length.toNat, backing⟩
  let before := if cold != 0 then ⟨true,0,[]⟩ else s
  return receipt (getStrings before need.toNat) ++ "|" ++ receipt (putStrings s)
