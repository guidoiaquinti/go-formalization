import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.TimeInitFormat

open GoLean.Encoding.Json

def main : IO Unit := runTuple fun row => do
  let custom :: base :: chars := row | throw (IO.userError "expected custom marker and previous base")
  let format := String.ofList (chars.map (Char.ofNat ∘ Int.toNat))
  let (ok, updated, layout) := timeInitFormat custom.toNat base.toNat "prior" format
  let bytes := String.intercalate "," (layout.toUTF8.data.toList.map toString)
  return s!"{ok} {updated}|{bytes}"
