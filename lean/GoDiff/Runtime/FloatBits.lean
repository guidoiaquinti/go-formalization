import GoLean.Runtime.FloatBits
import GoDiff.Math.Bits.Tuple

open GoLean.Runtime.FloatBits

def main : IO Unit := runTuple fun row => do
  let [a, b] := row | throw (IO.userError "expected two binary64 storage words")
  let x ← wordInput 64 a
  let y ← wordInput 64 b
  return s!"{(float64bits ⟨x⟩).toNat}|{(float64frombits x).storage.toNat}|{(abs ⟨x⟩).storage.toNat}|{(copysign ⟨x⟩ ⟨y⟩).storage.toNat}"
