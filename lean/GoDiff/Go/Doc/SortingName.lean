import GoDiff.Math.Bits.Tuple
import GoLean.Go.Doc.SortingName

open GoLean.Go.Doc

def main : IO Unit := runTuple fun row => do
  let shape :: name := row | throw (IO.userError "missing declaration shape")
  let name ← name.mapM (wordInput 8)
  let name := name.map BitVec.toNat
  let declaration := match shape with
    | 0 => none
    | 1 => some []
    | 2 => some [.other, .nilValue]
    | 3 => some [.other]
    | 4 => some [.nilValue]
    | 5 => some [.value []]
    | 6 => some [.value [none]]
    | _ => some [.value [some name, none]]
  match sortingName declaration with
  | .error () => return "panic"
  | .ok value => return "name:" ++ String.intercalate "," (value.map toString)
