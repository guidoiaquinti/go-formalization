import GoLean.Math.Big.NatDivInternal
import GoDiff.Math.Bits.Tuple

open GoLean.Math.Big.NatDivInternal
open GoLean.Math.Big.NatShiftGrow (pack unpack)

def main : IO Unit := runTuple fun row => do
  let [width, m, n, u, v, xHigh, xLow, yHigh, yLow] := row
    | throw (IO.userError "expected natural division work and word pairs")
  let w := width.toNat
  let ux := unpack w m.toNat u.toNat
  let vx := unpack w n.toNat v.toNat
  let a ← wordInput w xHigh
  let b ← wordInput w xLow
  let c ← wordInput w yHigh
  let d ← wordInput w yLow
  let qWords := m.toNat - n.toNat + 1
  let wire := fun (q, r) => s!"{pack w q}:{pack w r}"
  return s!"{wire (divBasic qWords ux vx)}|{wire (divRecursive qWords ux vx)}|{greaterThan a b c d}"
