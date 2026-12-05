import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.LookupFieldOrMethod

open GoLean.Go.Types.LookupFieldOrMethod

def main : IO Unit := runTuple fun row => do
  let [root, left, right, pointer, addressable, query] := row
    | throw (IO.userError "expected lookup fixture")
  let child (i : Nat) (mode : Int) : List Candidate :=
    if mode = 0 then []
    else if query = 0 then [⟨true, [i, 0], pointer != 0 || mode == 2, true⟩]
    else if query = 1 then [⟨false, [i, 0], pointer != 0 || mode == 2, false⟩]
    else []
  let direct := if root == 1 && query == 0 then [⟨false, [2], pointer != 0, false⟩] else []
  let path (indices : List Nat) := String.intercalate "," (indices.map toString)
  let levels := [direct, child 0 left ++ child 1 right]
  let blank := query == 3
  let namedPointer := pointer == 2
  let addr := addressable == 1
  let lookup := match lookupFieldOrMethod blank namedPointer addr levels with
    | .none => "missing"
    | .unavailable => "unavailable"
    | .ambiguous indices => "ambiguous:" ++ path indices
    | .found candidate => s!"{if candidate.method then "method" else "field"}:{path candidate.path}:{candidate.indirect}"
  let selected := match lookupSelection pointer.toNat blank namedPointer addr levels with
    | none => "none"
    | some candidate =>
      s!"{candidate.receiver}:{if candidate.method then "method" else "field"}:{path candidate.path}:{candidate.indirect}"
  return s!"{lookup} | {selected}"
