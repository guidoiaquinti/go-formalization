import GoDiff.Math.Bits.Tuple
import GoLean.Internal.ABI.FuncType

open GoLean.Internal.ABI

private def sliceText : Option ParamSlice → String
  | none => "nil"
  | some s => s!"{s.offset}:{s.entries.length}:{s.entries.length}:" ++
      String.intercalate "," (s.entries.map toString)

private def paramText : Option Nat → String
  | none => "panic"
  | some n => toString n

def main : IO Unit := runTuple fun row => do
  let width :: uncommon :: ni :: no :: i :: j :: params := row |
    throw (IO.userError "incomplete function metadata")
  let t : FuncMetadata := ⟨width.toNat, uncommon == 1, ni.toNat, no.toNat, params.map Int.toNat⟩
  let flags := if funcIsVariadic t then 1 else 0
  return s!"{funcNumIn t}|{funcNumOut t}|{flags}|{sliceText (funcInSlice t)}|{sliceText (funcOutSlice t)}|{paramText (funcIn t i)}|{paramText (funcOut t j)}"
