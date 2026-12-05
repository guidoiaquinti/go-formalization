import GoDiff.Math.Bits.Tuple
import GoLean.Math.Rand.GlobalUint32

open GoLean.Math.Rand

def main : IO Unit := runTuple fun row => do
  let [mode, word] := row | throw (IO.userError "expected source mode and word")
  let bits ← wordInput 63 word
  let installed : WordState :=
    if mode == 0 then none
    else some ⟨if mode == 3 then none else some bits, none,
      if mode == 2 then some none else none⟩
  let (value, calls) := globalUint32 installed
  return value.elim "panic" toString ++ ":" ++ toString calls.length
