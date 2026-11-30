import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.Intern

open GoLean.Encoding.Json.Intern

def main : IO Unit := runTuple fun row => do
  let [buf, old] := (row.drop 4).splitOn (-2) |
    throw (IO.userError "expected interned strings")
  let [lo, hi, enabled] := row.take 3 |
    throw (IO.userError "expected hash words and cache flag")
  let cache := if enabled == 0 then none else some (fun _ : Nat => [])
  let previous := makeString cache (old.map Int.toNat)
  let next := makeString (cache.map fun _ index =>
    if previous.slot == some index then previous.value else []) (buf.map Int.toNat)
  let render := fun r : Result => r.slot.map toString |>.getD "-"
  return s!"{hash64 lo.toNat.toUInt32 hi.toNat.toUInt32}|{render previous}|{render next}|{next.hit}"
