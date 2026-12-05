import GoDiff.Math.Bits.Tuple
import GoLean.Hash.Fnv.Marshal

open GoLean.Hash.Fnv.Marshal

def main : IO Unit := runTuple fun row => do
  let variant :: high :: low :: initial := row
    | throw (IO.userError "expected variant, two words and prefix bytes")
  let initial := initial.map Int.toNat
  let (appended, marshaled) ← match variant with
    | 0 => do
      let word ← wordInput 32 low
      pure (append32 word initial, marshal32 word)
    | 1 => do
      let word ← wordInput 32 low
      pure (append32a word initial, marshal32a word)
    | 2 => do
      let word ← wordInput 64 low
      pure (append64 word initial, marshal64 word)
    | 3 => do
      let word ← wordInput 64 low
      pure (append64a word initial, marshal64a word)
    | 4 => do
      let high ← wordInput 64 high
      let low ← wordInput 64 low
      pure (append128 high low initial, marshal128 high low)
    | 5 => do
      let high ← wordInput 64 high
      let low ← wordInput 64 low
      pure (append128a high low initial, marshal128a high low)
    | _ => throw (IO.userError "unknown FNV variant")
  let render (value : List Nat × Bool) :=
    String.intercalate " " (toString value.2 :: value.1.map toString)
  return render appended ++ " | " ++ render marshaled
