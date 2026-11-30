import GoLean.Crypto.HashRegistry
import GoDiff.Math.Bits.Tuple

open GoLean.Crypto.HashRegistry

private def constructorOf (tag : Int) : IO (Option Constructor) :=
  match tag with
  | 0 => pure none
  | 1 => pure (some .token)
  | 2 => pure (some .nilResult)
  | 3 => pure (some .raises)
  | _ => throw (IO.userError "invalid constructor tag")

private def observe (id : BitVec width) (entry : Option Constructor) : String :=
  let (result, called) := newHash id entry
  let label := match result with
    | .token => "token"
    | .nilResult => "nil"
    | .raises => "callback panic"
    | .unavailable message => message
  s!"{available id entry}|{called}|{label}"

private def evaluate (width : Nat) (input beforeTag candidateTag : Int) : IO String := do
  let id ← wordInput width input
  let before ← constructorOf beforeTag
  let candidate ← constructorOf candidateTag
  let (after, failure) := registerHash id before candidate
  return s!"{hashString id}|{observe id before}|{failure.getD "ok"}|{observe id after}"

def main : IO Unit := runTuple fun row => do
  match row with
  | [32, input, before, candidate] => evaluate 32 input before candidate
  | [64, input, before, candidate] => evaluate 64 input before candidate
  | _ => throw (IO.userError "expected width, ID, before tag, and registration tag")
