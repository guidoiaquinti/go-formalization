import GoLean.Archive.Zip.ReaderDecompressor
import GoDiff.Math.Bits.Tuple

open GoLean.Archive.Zip

def main : IO Unit := runTuple fun row => do
  let [key, profile] := row |
    throw (IO.userError "expected a method ID and a local registry profile")
  let method ← wordInput 16 key
  let next := method + 1
  let localLookup := fun key =>
    if profile == 1 && key == method then some none
    else if profile == 2 && key == method then some (some 4)
    else if profile == 3 && key == next then some (some 5)
    else none
  let globalLookup := fun key =>
    if key == 0 then some 1
    else if key == 8 then some 2
    else if key == 65535 then some 3
    else none
  let globalLoad := fun key =>
    if key == 65534 then some none else (globalLookup key).map some
  let selected := if profile == 4 then packageDecompressor method globalLoad
    else readerDecompressor method localLookup (fun key => packageDecompressor key globalLoad)
  return toString (selected.getD 0)
