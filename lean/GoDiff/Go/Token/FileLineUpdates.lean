import GoDiff.Math.Bits.Tuple
import GoLean.Go.Token.FileLineUpdates

open GoLean.Go.Token

private def table (present : Int) (offsets : List Int) : Option (List Int) :=
  if present = 0 then none else some offsets

private def showTable : Option (List Int) → String
  | none => "nil"
  | some offsets => "[" ++ String.intercalate "," (offsets.map toString) ++ "]"

def main : IO Unit := runTuple fun row => do
  let size :: offset :: oldPresent :: oldLen :: newPresent :: offsets := row
    | throw (IO.userError "expected table with old length and proposed offsets")
  let old := table oldPresent (offsets.take oldLen.toNat)
  let proposed := table newPresent (offsets.drop oldLen.toNat)
  let added := fileAddLine size offset old
  let (accepted, installed) := fileSetLines size old proposed
  return s!"{showTable added} {accepted} {showTable installed}"
