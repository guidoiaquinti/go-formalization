import GoDiff.Math.Bits.Tuple
import GoLean.Math.Rand.Words

open GoLean.Math.Rand

private def render (result : WordResult) : String :=
  let value := result.1.elim "panic" toString
  let calls := String.join (result.2.map fun call =>
    match call with
    | .int63 => "i"
    | .uint64 => "u")
  value ++ ":" ++ calls

def main : IO Unit := runTuple fun row => do
  let [width, mode, raise, a, b, wide] := row |
    throw (IO.userError "expected width, source mode, failing call and source words")
  let first ← wordInput 63 a
  let second ← wordInput 63 b
  let full ← wordInput 64 wide
  let src : WordState :=
    if mode == 0 then none else
      some ⟨if raise == 1 then none else some first,
            if raise == 2 then none else some second,
            if mode == 2 then some (if raise == 1 then none else some full) else none⟩
  return String.intercalate " " ([
    randInt width.toNat src, randInt31 src, randInt63 src, randUint32 src, randUint64 src
  ].map render)
