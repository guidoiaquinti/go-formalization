import GoDiff.Math.Bits.Tuple
import GoLean.Reflect.TypeSize

open GoLean.Reflect.TypeSize

def main : IO Unit := runTuple fun row => do
  let [width, bytes, alignment] := row | throw (IO.userError "expected native width, size and alignment")
  let word ← wordInput width.toNat bytes
  let alignmentByte ← wordInput 8 alignment
  return toString (typeSize ⟨word, alignmentByte⟩).toNat
