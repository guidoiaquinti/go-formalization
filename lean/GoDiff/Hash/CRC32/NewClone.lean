import GoDiff.Math.Bits.Tuple
import GoLean.Hash.CRC32.NewClone

open GoLean.Hash.CRC32.NewClone

def main : IO Unit := runTuple fun row => do
  match row with
  | [0, table, ready] =>
    let (state, ready) := newDigest table.toNat (ready != 0)
    return s!"{state.word.toNat} {state.table} {ready}"
  | [1, ready] =>
    let (state, ready) := newIEEE (ready != 0)
    return s!"{state.word.toNat} {state.table} {ready}"
  | [2, present, table, word] =>
    let word ← wordInput 32 word
    let state := if present = 0 then none else some ⟨word.toNat.toUInt32, table.toNat⟩
    return (clone state).elim "panic" (fun d => s!"{d.word.toNat} {d.table}")
  | _ => throw (IO.userError "expected constructor or clone profile")
