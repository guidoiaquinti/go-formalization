import GoLean.Internal.Strconv.FloatPrefix
import GoDiff.Math.Bits.Tuple

open GoLean.Internal.Strconv

def main : IO Unit := runTuple fun row => do
  let size :: bytes := row | throw (IO.userError "expected input size and bytes")
  let raw ← bytes.mapM fun byte => (·.toNat) <$> wordInput 8 byte
  let input := raw.take size.toNat
  let expected := raw.drop size.toNat
  let (word, consumed, ok) := special input
  return s!"{commonPrefixLenIgnoreCase input expected} {word.word.toNat} {consumed} {ok}"
