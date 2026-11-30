import GoLean.Go.Types.TypeSetMethods
import GoDiff.Math.Bits.Tuple

open GoLean.Go.Types.ObjectID GoLean.Go.Types.TypeSetMethods

private def bytes (s : String) : Bytes := s.toUTF8.data.toList.map UInt8.toNat
private def packages : List PackagePath := [none, some (bytes "alpha"), some (bytes "alpha"), some (bytes "beta"), some []]
private def names := ["A", "a", "K", "k", "_", "missing", "K", "B"].map bytes

private def pool : List Method :=
  [⟨1, ⟨packages[1]!, names[0]!⟩⟩, ⟨2, ⟨packages[0]!, names[1]!⟩⟩,
   ⟨3, ⟨packages[1]!, names[1]!⟩⟩, ⟨4, ⟨packages[3]!, names[1]!⟩⟩,
   ⟨5, ⟨packages[3]!, names[2]!⟩⟩, ⟨6, ⟨packages[3]!, names[3]!⟩⟩,
   ⟨7, ⟨packages[4]!, names[4]!⟩⟩]

private def render : Option (Nat × Method) → String
  | none => "-1:0"
  | some (i, m) => s!"{i}:{m.identity}"

def main : IO Unit := runTuple fun row => do
  let [mask, i, pkg, query, fold] := row | throw (IO.userError "invalid method fixture")
  let ms := pool.filter fun m => mask.toNat.testBit (m.identity-1)
  let p := packages[pkg.toNat]!
  let name := names[query.toNat]!
  let item := (method ms i).map (fun m => toString m.identity) |>.getD "panic"
  return s!"{numMethods ms}|{item}|{render (methodIndex ms p name (fold != 0))}|{render (lookupMethod ms p name (fold != 0))}"
