import GoLean.Strconv.ByteSearch
import GoDiff.Math.Bits.Tuple

def main : IO Unit := runTuple fun fields => do
  let target :: bytes := fields | throw (IO.userError "expected target followed by bytes")
  unless fields.all (fun x => 0 ≤ x && x < 256) do
    throw (IO.userError "invalid input byte")
  let bytes := bytes.map fun b => b.toNat.toUInt8
  let target := target.toNat.toUInt8
  let index := (GoLean.Strconv.index bytes target).map Int.ofNat |>.getD (-1)
  return s!"{index} {GoLean.Strconv.contains bytes target}"
