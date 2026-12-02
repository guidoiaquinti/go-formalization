import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Sha1.Init

open GoLean.Crypto.Sha1

def main : IO Unit := runTuple fun row => do
  unless row.length = 21 do throw (IO.userError "expected 21 hash slots")
  let prior := fun slot => if row[slot]? == some 1 then some sha1New else none
  let flags := (List.range 21).map fun slot =>
    if (registerSha1 prior slot).isSome then "1" else "0"
  let some state := registerSha1 prior 3 | throw (IO.userError "SHA1 slot is empty")
  let words := state.words.map (fun word => toString word.toNat)
  return String.intercalate " " (flags ++ words ++ [toString state.buffered, toString state.length.toNat])
