import GoDiff.Math.Bits.Tuple
import GoLean.IO.Pipe

open GoLean.IO

def main : IO Unit := runTuple fun row => do
  let mode :: a :: b :: rest := row | throw (IO.userError "expected pipe transfer profile")
  let slot (tag : Int) := if tag = 0 then none else some tag.toNat
  let run (read : PipeState → Nat → Nat → Nat × Option Nat)
      (write : Nat → List Nat → Nat → Nat × Option Nat) :=
    let (n, err) := if mode = 0 then read ⟨false, none, none⟩ a.toNat b.toNat
      else if mode = 1 then read ⟨true, slot a, slot b⟩ 0 0
      else write a.toNat (rest.map Int.toNat) b.toNat
    s!"{n} {err.getD 0}"
  return s!"{run pipeReaderRead pipeWriterWrite} | {run pipeRead pipeWrite}"
