import GoDiff.Math.Bits.Tuple
import GoLean.Path.Normalize

open GoLean.Path

private def decode : Nat → List Int → List (List (BitVec 8))
  | 0, _ => []
  | _ + 1, [] => []
  | fuel + 1, size :: rest =>
    ((rest.take size.toNat).map (BitVec.ofInt 8)) :: decode fuel (rest.drop size.toNat)

private def display (bytes : List (BitVec 8)) : String :=
  String.intercalate "," (bytes.map (fun b => toString b.toNat))

def main : IO Unit := runTuple fun row => do
  let count :: data := row | throw (IO.userError "expected part count and parts")
  let parts := decode count.toNat data
  let first := parts.headD []
  return s!"{display (clean first)}|{display (dir first)}|{display (join parts)}"
