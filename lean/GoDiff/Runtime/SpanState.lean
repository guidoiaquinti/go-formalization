import GoLean.Runtime.SpanState
import GoDiff.Math.Bits.Tuple

open GoLean.Runtime.SpanState

def main : IO Unit := runTuple fun row => do
  let [old, new, null] := row | throw (IO.userError "invalid span state fixture")
  let box := if null == 0 then some old.toNat.toUInt8 else none
  let stored := set box new.toNat.toUInt8
  match get box, stored, get stored with
  | some old, some updated, some reread => return s!"{old} {updated} {reread}"
  | none, none, none => return "panic panic"
  | _, _, _ => throw (IO.userError "inconsistent state box")
