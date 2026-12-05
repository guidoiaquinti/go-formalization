import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.NamedLookupMethod

open GoLean.Go.Types.ObjectID
open GoLean.Go.Types.NamedLookupMethod

private def pkg (code : Int) : PackagePath :=
  if code < 0 then none
  else some (if code == 0 then [] else [code.toNat])

private def names : List Int → IO (List Bytes)
  | [] => pure []
  | n :: raw => do
    let size := n.toNat
    if n < 0 || raw.length < size then throw (IO.userError "bad name size")
    return (raw.take size).map Int.toNat :: (← names (raw.drop size))
termination_by row => row.length
decreasing_by simp; omega

def main : IO Unit := runTuple fun row => do
  let owner :: caller :: fold :: instanceOffset :: raw := row
    | throw (IO.userError "expected owner, caller, fold, receiver and names")
  let query :: origin ← names raw | throw (IO.userError "expected query")
  return match lookup (pkg owner) (pkg caller) query (fold == 1) origin
      (fun i => instanceOffset.toNat + i) with
    | none => "miss"
    | some (i, method) => s!"{i}:{method}"
