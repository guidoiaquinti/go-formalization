import GoDiff.Math.Bits.Tuple
import GoLean.Compress.Flate.SkipLiterals

open GoLean.Compress.Flate

def main : IO Unit := runTuple fun row => do
  let [counter, chain, index, ending, maxInsert, count, avail, failed] := row
    | throw (IO.userError "expected skip-literals fields")
  let r := skipLiterals counter.toNat chain.toNat index.toNat ending.toNat maxInsert.toNat
    count.toNat (avail != 0) (failed != 0)
  let block := (r.block.map Int.ofNat).getD (-1)
  return s!"{r.index} {r.byteAvailable} {r.tokenCount} {r.emitted.length} {r.inserted.length} {block} {r.ok}"
