import GoLean.Archive.Zip.RegisterCodecs
import GoDiff.Math.Bits.Tuple

open GoLean.Archive.Zip

private def tag : Option (Option Nat) → Nat
  | none => 0
  | some none => 1
  | some (some value) => value

private def observe (method peer : BitVec 16) (r : CodecRegistration) : String :=
  s!"{r.panicMessage.getD "ok"}:{tag (r.table method)}:{tag (r.table peer)}"

def main : IO Unit := runTuple fun row => do
  let [key, prior, replacement] := row |
    throw (IO.userError "expected method ID, prior binding and replacement")
  let method ← wordInput 16 key
  let peer : BitVec 16 := if method == 0 then 8 else 0
  let table : CodecTable := fun k =>
    if k == peer then some (some 33)
    else if k != method || prior == 0 then none
    else if prior == 1 then some none
    else if prior == 2 then some (some 11)
    else some (some 33)
  let callback := if replacement == 0 then none else some 22
  return observe method peer (registerCompressor table method callback) ++ "|" ++
    observe method peer (registerDecompressor table method callback)
