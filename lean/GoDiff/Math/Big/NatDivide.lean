import GoLean.Math.Big.NatDivide
import GoDiff.Math.Bits.Tuple

open GoLean.Math.Big (NatStorage NatStorageResult)
open GoLean.Math.Big.NatShiftGrow (pack unpack)
open GoLean.Math.Big.NatDivide

private def wire (dst : NatStorage width) (r : NatStorageResult width) : String :=
  let code := fun b : Bool => if b then 1 else 0
  let z := r.slice
  let old := if r.reused then z.backing else dst.backing
  s!"{z.length}:{z.backing.length}:{code z.nilSlice}:{code r.reused}:{pack width z.backing}:{pack width old}"

def main : IO Unit := runTuple fun row => do
  let [width, z, qCap, qNil, t, rCap, rNil, u, m, v, n] := row
    | throw (IO.userError "expected natural division fixture")
  let w := width.toNat
  let q : NatStorage w := ⟨unpack w qCap.toNat z.toNat, qCap.toNat / 2, qNil != 0⟩
  let r : NatStorage w := ⟨unpack w rCap.toNat t.toNat, rCap.toNat / 2, rNil != 0⟩
  let x := unpack w m.toNat u.toNat
  let y := unpack w n.toNat v.toNat
  let result := fun (d : NatStorageResult w × NatStorageResult w) => wire q d.1 ++ "/" ++ wire r d.2
  let direct := if n ≥ 2 && u ≥ v then result (divLarge q r x y) else "-"
  return result (divide q r x y) ++ "|" ++ direct
