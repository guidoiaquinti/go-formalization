import GoDiff.Math.Bits.Tuple
import GoLean.Cmd.Link.Internal.Ld.SymbolRegistration

open GoLean.Cmd.Link.Internal.Ld.SymbolRegistration

private def step (state : State) (op : Nat) : State :=
  let symbol := op % 6
  if op < 6 then addMachoSym state symbol (symbol ≥ 3) (symbol = 1 || symbol = 2 || symbol = 3)
  else addPELabelSym state symbol

private def render [ToString α] (values : List α) : String :=
  "[" ++ String.intercalate "," (values.map toString) ++ "]"

def main : IO Unit := runTuple fun row => do
  let pre :: ops := row | throw (IO.userError "expected symbol registration fixture")
  let prefixOps := if pre = 1 then [2, 9] else if pre = 2 then [0, 3, 3, 6, 11] else []
  let state := (prefixOps ++ ops.map Int.toNat).foldl step empty
  return s!"{state.next}|{render state.ordered}|{render state.counts}|{render state.dynIDs}|{render (state.labels.map (fun b => if b then 1 else 0))}"
