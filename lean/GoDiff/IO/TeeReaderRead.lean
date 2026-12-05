import GoDiff.Math.Bits.Tuple
import GoLean.IO.TeeReader

def main : IO Unit := runTuple fun row => do
  let [n, rerr, written, werr, start] := row
    | throw (IO.userError "expected read and write results with payload seed")
  let failure (tag : Int) := if tag = 0 then none else some tag
  let payload := (List.range n.toNat).map fun i => (start.toNat + 17 * i) % 256
  let buffer := payload ++ [165, 165]
  let (count, err) := GoLean.IO.teeReaderRead n.toNat (failure rerr) fun count =>
    let sent := buffer.take count
    if sent = payload then (min written.toNat sent.length, failure werr)
    else (0, some 4)
  return s!"{count} {err.getD 0}"
