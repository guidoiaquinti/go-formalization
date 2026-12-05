import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.IdenticalInstance

open GoLean.Go.Types.IdenticalInstance

def main : IO Unit := runTuple fun row => do
  let xOrigin :: yOrigin :: xLength :: yLength :: raw := row |
    throw (IO.userError "incomplete instance pair")
  if raw.length != xLength.toNat + yLength.toNat then
    throw (IO.userError "wrong argument count")
  let left := (raw.take xLength.toNat).map Int.toNat
  let right := (raw.drop xLength.toNat).map Int.toNat
  return toString (identicalInstance xOrigin.toNat left yOrigin.toNat right)
