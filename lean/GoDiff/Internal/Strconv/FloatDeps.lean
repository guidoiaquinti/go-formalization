import GoLean.Internal.Strconv.FloatDeps
import GoDiff.Math.Bits.Tuple

open GoLean.Internal.Strconv

def main : IO Unit := runTuple fun row => do
  let [word, narrow, sign] := row | throw (IO.userError "expected binary64, binary32 and sign")
  let word ← wordInput 64 word
  let narrow ← wordInput 32 narrow
  return s!"{(float64frombits word).word.toNat} {(float32frombits narrow).word.toNat} {(float64bits ⟨word⟩).toNat} {(float32bits ⟨narrow⟩).toNat} {isNaN ⟨word⟩} {(inf sign).word.toNat} {nan.word.toNat}"
