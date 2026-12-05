import GoDiff.Math.Bits.Tuple
import GoLean.Go.Doc.UpdateBasicLitPos

open GoLean.Go.Doc

def main : IO Unit := runTuple fun row => do
  let width :: present :: oldStart :: oldEnd :: position :: kind :: raw := row |
    throw (IO.userError "incomplete BasicLit position profile")
  let width := width.toNat
  let input : Option (BasicLitPosition width) :=
    if present == 0 then none else
    some ⟨BitVec.ofInt width oldStart, BitVec.ofInt width oldEnd,
      raw.map (UInt8.ofNat ∘ Int.toNat), kind.toNat⟩
  let some updated := updateBasicLitPos input (BitVec.ofInt width position) | return "panic"
  let value := String.intercalate "," (updated.value.map (toString ∘ UInt8.toNat))
  return String.intercalate ":" [toString updated.valuePos.toInt, toString updated.valueEnd.toInt,
    toString (basicLitEnd updated).toInt, toString updated.kind, value]
