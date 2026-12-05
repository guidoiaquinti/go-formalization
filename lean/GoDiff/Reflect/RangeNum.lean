import GoDiff.Math.Bits.Tuple
import GoLean.Reflect.RangeNum

open GoLean.Reflect.RangeNum

def main : IO Unit := runTuple fun row => do
  let [width, signed, n, budget, builtin, target, named] := row |
    throw (IO.userError "expected width, signedness, bound, budget, and descriptors")
  let entries := rangeNum width.toNat (signed == 1) n budget.toNat
    builtin.toNat target.toNat (named == 1)
  return "|" ++ String.intercalate "," (entries.map fun (descriptor, value) =>
    s!"{descriptor}:{value}")
