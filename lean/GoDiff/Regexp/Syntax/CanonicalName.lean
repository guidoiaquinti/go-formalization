import GoLean.Regexp.Syntax.CanonicalName
import GoDiff.Math.Bits.Tuple

open GoLean.Regexp.Syntax

def main : IO Unit := runTuple fun row => do
  let 0 :: bytes := row | throw (IO.userError "missing row marker")
  let input ← bytes.mapM (fun byte => (·.toNat) <$> wordInput 8 byte)
  return String.intercalate " " ("0" :: (canonicalName input).map toString)
