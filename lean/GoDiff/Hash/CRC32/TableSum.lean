import GoDiff.Math.Bits.Tuple
import GoLean.Hash.CRC32.TableSum

open GoLean.Hash.CRC32

private def generatedWord (seed : UInt64) (index : UInt8) : UInt32 :=
  let word := seed + (index.toUInt64 + 1) * 0x9e3779b97f4a7c15
  let word := (word ^^^ (word >>> 30)) * 0xbf58476d1ce4e5b9
  let word := (word ^^^ (word >>> 27)) * 0x94d049bb133111eb
  (word ^^^ (word >>> 31)).toUInt32

def main : IO Unit := runTuple fun row => do
  let table ← match row with
    | [0] => pure none
    | [1, seed] =>
      let seed ← wordInput 64 seed
      pure (some (generatedWord (UInt64.ofNat seed.toNat)))
    | 2 :: words =>
      let words ← words.mapM (wordInput 32)
      if words.length != 256 then throw (IO.userError "expected 256 table words")
      let words := words.toArray
      pure (some fun i => (words[i.toNat]?.getD 0).toNat.toUInt32)
    | _ => throw (IO.userError "expected nil, generated or explicit table")
  return toString (tableSum table)
