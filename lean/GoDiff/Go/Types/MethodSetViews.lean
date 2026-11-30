import GoLean.Go.Types.MethodSetViews
import GoDiff.Math.Bits.Tuple

open GoLean.Go.Types.MethodSetViews

private def pool : List Method :=
  [⟨1, "M", "method (T) M()"⟩, ⟨2, "Z", "method (T) Z()"⟩,
   ⟨3, "_.a", "method (T) a()"⟩, ⟨4, "alpha/a.a", "method (T) a()"⟩,
   ⟨5, "beta/b.a", "method (T) a()"⟩]

private def keys : List String := ["M", "Z", "_.a", "alpha/a.a", "beta/b.a", "alpha/a.b", "Q"]

private def textCode (s : String) : String :=
  String.intercalate "," (s.toList.map fun c => toString c.toNat)

def main : IO Unit := runTuple fun row => do
  let [present, mask, i, key, stop] := row | throw (IO.userError "invalid method set fixture")
  if present == 0 then return "panic|panic|panic|panic|panic"
  let xs := pool.filter fun m => mask.toNat.testBit (m.id - 1)
  let some k := keys[key.toNat]? | throw (IO.userError "invalid method lookup key")
  let indexed := ((atIndex xs i).map fun m => toString m.id).getD "panic"
  let found := ((lookup xs k).map fun m => toString m.id).getD "nil"
  let yielded := String.intercalate "," ((methods xs stop.toNat).map fun m => toString m.id)
  return s!"{len xs}|{indexed}|{found}|{yielded}|{textCode (methodString xs)}"
