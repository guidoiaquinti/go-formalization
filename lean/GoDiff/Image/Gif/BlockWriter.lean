import GoDiff.Math.Bits.Tuple
import GoLean.Image.Gif.BlockWriter

open GoLean.Image.Gif

def main : IO Unit := runTuple fun row => do
  let size :: seed :: failure :: prefailed :: single :: _ := row
    | throw (IO.userError "expected block writer case")
  let initial := blockWriterSetup {pending := [44], failure := failure.toNat, err := prefailed == 1}
  let data := (List.range size.toNat).map fun idx => (idx + seed.toNat) % 256
  let (count, next) := if single == 1 then
    let next := blockWriterWriteByte initial seed.toNat
    (if next.err then 0 else 1, next)
    else blockWriterWrite initial data
  let after := blockWriterClose next
  let output := String.intercalate "," (after.output.map toString)
  return s!"{initial.pending.length}|{count}|{blockWriterFlush next}|{next.pending.length}|{after.err}|{after.calls}|{output}"
