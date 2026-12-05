import GoDiff.Math.Bits.Tuple
import GoDiff.Internal.FmtSort.KeyInput
import GoLean.Internal.FmtSort.Sort

open GoLean.Internal.FmtSort

private def pairs (kind : Int) : List Int → List (Key × Int)
  | first :: second :: value :: rest =>
    (GoDiff.FmtSort.key kind first second, value) :: pairs kind rest
  | _ => []

def main : IO Unit := runTuple fun row => do
  let kind :: data := row | throw (IO.userError "expected key kind and map entries")
  let entries := if kind < 0 then none else some (pairs kind data)
  return (sort entries).elim "nil" fun result =>
    "[" ++ String.intercalate "," (result.map (toString ∘ Prod.snd)) ++ "]"
