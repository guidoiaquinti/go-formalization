import GoDiff.Math.Bits.Tuple
import GoLean.Go.Token.FileSetIterate

open GoLean.Go.Token

private def render (values : List Nat) : String :=
  "[" ++ String.intercalate "," (values.map toString) ++ "]"

def main : IO Unit := runTuple fun row => do
  let [count, stop, mode] := row | throw (IO.userError "expected iteration profile")
  let files := (List.range count.toNat).map (· + 1)
  let plan := (List.range (count.toNat + 2)).map fun index =>
    let action := if mode == 1 then IterAction.removeCurrent
      else if mode == 2 && index == 0 then .append (count.toNat + 1)
      else .keep
    (Int.ofNat index != stop, action)
  let (visited, final) := fileSetIterate files plan
  return s!"{render visited} {render final}"
