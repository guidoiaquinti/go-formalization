import GoLean.Math.Big.GCDUpdates
import GoDiff.Math.Bits.Tuple

open GoLean.Math.Big.GCDUpdates

def main : IO Unit := runTuple fun row => do
  let [operation, mode, a, b, u0, u1, v0, v1] := row
    | throw (IO.userError "expected operation, mode, inputs and coefficient fields")
  match operation with
  | 0 =>
    match euclidUpdate a b u0 u1 (mode != 0) with
    | none => return "divide by zero"
    | some r => return s!"{r.nextA}|{r.nextB}|{r.nextR}|{r.nextUa}|{r.nextUb}|{r.quotientScratch}"
  | 1 =>
    let r := lehmerUpdate a b u0.toNat u1.toNat v0.toNat v1.toNat (mode != 0)
    return s!"{r.nextA}|{r.nextB}|{r.q}|{r.r}|{r.qNegative}|{r.rNegative}"
  | _ => throw (IO.userError "unknown GCD update operation")
