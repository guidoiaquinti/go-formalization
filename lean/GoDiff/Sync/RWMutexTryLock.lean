import GoDiff.Math.Bits.Tuple
import GoLean.Sync.RWMutexTryLock

def main : IO Unit := runTuple fun row => do
  let [writer, readers] := row | throw (IO.userError "expected writer flag and reader count")
  let state : GoLean.Sync.RWLockState := ⟨writer == 1, readers⟩
  let render := fun (result : Bool × GoLean.Sync.RWLockState) =>
    let (acquired, after) := result
    s!"{acquired} {after.writerHeld} {after.readerCount}"
  return render (GoLean.Sync.rwMutexTryLock state) ++ " | " ++
    render (GoLean.Sync.rwMutexTryRLock state)
