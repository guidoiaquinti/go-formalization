import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.GetBufferedDecoder

def main : IO Unit := runTuple fun row => do
  let exported :: reused :: count :: tail := row | throw (IO.userError "expected reuse and byte count")
  let input := (tail.take count.toNat).map Int.toNat
  let updates := (tail.drop count.toNat).map fun code => (decide (code ≥ 2), code % 2 == 1)
  let get := if exported == 0 then GoLean.Encoding.Json.getBufferedDecoder
    else GoLean.Encoding.Json.exportGetBufferedDecoder
  let (id, d) := get
    (if reused == 0 then none else some 1) 0 input updates
  let bytes := String.intercalate "," (d.unread.map toString)
  return s!"{id} {d.reader} {d.offset} {d.depth} {d.allowDuplicateNames} {d.allowInvalidUTF8}|{bytes}"
