import GoDiff.Math.Bits.Tuple
import GoLean.Compress.Flate.MatchAtEnd

open GoLean.Compress.Flate

def main : IO Unit := runTuple fun row => do
  let oldLen :: oldOffset :: look :: maxInsert :: candidate :: count :: fail :: bytes := row
    | throw (IO.userError "missing match metadata")
  let window := bytes.map (BitVec.ofInt 8)
  let key := (hash4 (window.drop (48 + oldLen.toNat))).getD 0
  let head := fun h => if h == key then candidate + 100 + oldLen else 0
  let r := tryBetterMatchAtEnd window head 100 49 maxInsert.toNat oldLen.toNat oldOffset.toNat
    look.toNat count.toNat (fail != 0)
  let block := (r.block.map Int.ofNat).getD (-1)
  return s!"{r.length} {r.offset} {r.index} {r.tokens} {r.literals.length} {r.inserted.length} {block} {r.failed}"
