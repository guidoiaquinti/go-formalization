import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.TypeParamsByIdSwap

open GoLean.Go.Types.TypeParamsByIdSwap

private def pointer (raw : Int) : Option Nat :=
  if raw < 0 then none else some raw.toNat

def main : IO Unit := runTuple fun row => do
  let i :: j :: raw := row | throw (IO.userError "expected two indices and slice slots")
  let (panicked, slots) := swap (fun k => pointer (raw[k]?.getD (-1))) raw.length i j
  let state := (List.range raw.length).map fun k => (slots k).elim "-1" toString
  return (if panicked then "panic:" else "ok:") ++ String.intercalate "," state
