import GoLean.Crypto.Internal.Boring.BigWords
import GoDiff.Math.Bits.Tuple

open GoLean.Crypto.Internal.Boring.BigWords

private def showView (v : View) : String :=
  s!"{if v.nil then 1 else 0};{v.capacity};{if v.shares then 1 else 0};" ++
    String.intercalate "," (v.words.map toString)

def main : IO Unit := runTuple fun row => do
  let isNil :: raw := row | throw (IO.userError "expected big word row")
  let limbs ← raw.mapM fun word => (·.toNat) <$> wordInput 64 word
  let input := if isNil != 0 then none else some limbs
  let normalized := input.map GoLean.Math.Big.IntMagnitude.setBits
  return s!"{showView (enc normalized)}|{showView (dec input)}"
