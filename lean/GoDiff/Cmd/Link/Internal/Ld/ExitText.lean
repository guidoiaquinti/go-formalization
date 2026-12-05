import GoDiff.Math.Bits.Tuple
import GoLean.Cmd.Link.Internal.Ld.ExitText

open GoLean.Cmd.Link.Internal.Ld.ExitText

private def render (values : List Nat) : String :=
  "[" ++ String.intercalate "," (values.map toString) ++ "]"

private def exitResult (r : ExitResult) : String :=
  s!"{render r.trace}:{r.pending.length}:{r.panicCode}"

def main : IO Unit := runTuple fun row => do
  let size :: callbacks :: rest := row | throw (IO.userError "expected exit and text fixture")
  let actions := (rest.take callbacks.toNat).map Int.toNat
  let input := (rest.drop callbacks.toNat).map Int.toNat
  let queue := actions.zipIdx.foldl (fun queue (action, i) => atExit queue ⟨i, action⟩) []
  let first := runAtExitFuncs queue
  let second := runAtExitFuncs first.pending
  let (panicked, dest) := stringToUint32 input (List.replicate size.toNat 0xdeadbeef)
  return s!"{queue.length}|{exitResult first}|{exitResult second}|{render (artrim input)}|{if panicked then 1 else 0}:{render dest}"
