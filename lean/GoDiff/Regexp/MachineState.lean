import GoDiff.Math.Bits.Tuple
import GoLean.Regexp.MachineState

open GoLean.Regexp

private def flag (value : Bool) : Nat := if value then 1 else 0
private def shape (s : MachineCaptures) : String :=
  s!"{s.capacity.map toString |>.getD "-1"}:{s.length}"

private def threadShapes : List Int → Nat → List MachineThread
  | len :: cap :: rest, id =>
    ⟨id, ⟨if cap < 0 then none else some cap.toNat, len.toNat⟩⟩ :: threadShapes rest (id+1)
  | _, _ => []

private def threads (xs : List MachineThread) : String :=
  String.intercalate "," (xs.map fun t => s!"{t.identity}:{shape t.captures}")

def main : IO Unit := runTuple fun row => do
  let before :: after :: op :: matchLength :: matchCapacity :: ncap :: instruction :: count :: rest := row
    | throw (IO.userError "expected regexp machine fixture")
  let pool := threadShapes (rest.take (2*count.toNat)) 1
  let dense := ((rest.drop (2*count.toNat)).map fun n =>
    if n = 0 then none else some n.toNat)
  let m : MachinePool := ⟨⟨if matchCapacity < 0 then none else some matchCapacity.toNat, matchLength.toNat⟩, pool, dense⟩
  let (ok, initialized) := machineInit m ncap
  let (allocated, inst, afterAlloc) := machineAlloc m instruction.toNat
  let (cleared, remaining) := machineClear (m.pool.map MachineThread.identity) dense
  return s!"{flag (lazyFlagMatch before after (BitVec.ofNat 8 op.toNat))} | {flag ok} {shape initialized.captures} {threads initialized.pool} | {allocated.identity} {shape allocated.captures} {inst} {threads afterAlloc.pool} | {String.intercalate "," (cleared.map toString)} {remaining.length}"
