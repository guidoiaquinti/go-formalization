import GoDiff.Math.Bits.Tuple
import GoLean.Container.Ring.Len

open GoLean.Container.Ring

def main : IO Unit := runTuple fun row => do
  let [mode, count] := row | throw (IO.userError "expected ring mode and tail count")
  let shape : RingShape ← match mode, count with
    | 0, 0 => pure .empty
    | 1, 0 => pure .uninitialized
    | 2, count => pure (.linked (List.replicate count.toNat ()))
    | _, _ => throw (IO.userError "invalid ring mode or tail count")
  let (len, finalShape) := ringLen shape
  let linked := match finalShape with
    | .linked _ => 1
    | _ => 0
  return s!"{len} {linked}"
