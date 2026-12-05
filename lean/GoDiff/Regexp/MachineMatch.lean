import GoDiff.Math.Bits.Tuple
import GoLean.Regexp.MachineMatch

open GoLean.Regexp.MachineMatch
open GoLean.Regexp.Syntax.ProgramWalk (Inst)

private def flag (value : Bool) : Nat := if value then 1 else 0
private def caps (xs : List Int) : String := "[" ++ String.intercalate "," (xs.map toString) ++ "]"
private def queue (xs : Queue) : String :=
  String.intercalate ";" (xs.map fun e => s!"{e.pc}:{(e.caps.map caps).getD "nil"}")

private def decode : Nat → List Int → List Inst
  | fuel+1, op :: out :: arg :: count :: rest =>
    ⟨op.toNat, out.toNat, arg.toNat, (rest.take count.toNat).toArray⟩ :: decode fuel (rest.drop count.toNat)
  | _, _ => []

def main : IO Unit := runTuple fun row => do
  let longest :: start :: cond :: size :: pos :: pc :: textLen :: rest := row
    | throw (IO.userError "expected matcher fixture")
  let text := (rest.take textLen.toNat).map Int.toNat
  let code := (decode rest.length (rest.drop textLen.toNat)).toArray
  let (rune, width) := readRune text pos.toNat
  let (nextRune, _) := readRune text (pos.toNat+width)
  let captures := (List.replicate size.toNat (-1)).set 0 pos
  let added := add code [] pc.toNat pos (previousRune text pos.toNat) rune captures
  let stepped := step code (longest = 1) pos (pos+width) rune nextRune added
    ⟨false, List.replicate size.toNat (-1), []⟩
  let (matched, found) := runMatch code start.toNat cond.toNat (longest = 1) text pos.toNat size.toNat
  return s!"{queue added} | {flag stepped.matched} {caps stepped.caps} {queue stepped.next} | {flag matched} {caps found}"
