import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Md5.Init

open GoLean.Crypto.Md5

def main : IO Unit := runTuple fun row => do
  unless row.length = 21 do throw (IO.userError "expected 21 hash slots")
  let prior := fun slot => if row[slot]? == some 1 then some md5New else none
  let flags := (List.range 21).map fun slot =>
    if (registerMd5 prior slot).isSome then "1" else "0"
  let some state := registerMd5 prior 2 | throw (IO.userError "MD5 slot is empty")
  let words := state.words.map (fun word => toString word.toNat)
  return String.intercalate " " (flags ++ words ++ [toString state.buffered, toString state.length.toNat])
