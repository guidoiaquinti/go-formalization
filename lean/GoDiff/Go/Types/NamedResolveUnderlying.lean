import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.NamedResolveUnderlying

open GoLean.Go.Types.NamedResolveUnderlying

private def snapshot (slots : List (Option Nat)) : String :=
  String.intercalate "," (slots.map fun slot => slot.elim "-1" toString)

def main : IO Unit := runTuple fun row => do
  let terminal :: initial := row | throw (IO.userError "expected terminal and named cache path")
  let slots := initial.map fun num => if num < 0 then none else some num.toNat
  let (_, first) := resolve terminal.toNat slots
  let (_, second) := resolve terminal.toNat first
  return snapshot first ++ ";" ++ snapshot second
