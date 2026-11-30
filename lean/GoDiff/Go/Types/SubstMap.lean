import GoLean.Go.Types.SubstMap
import GoDiff.Math.Bits.Tuple

open GoLean.Go.Types.SubstMap

private def render : Option Map → String
  | none => "panic"
  | some m => s!"{empty m}:{m.length}:{lookup m 4}:{lookup m 1}:{lookup m 2}"

def main : IO Unit := runTuple fun row => do
  match row with
  | cmd :: n :: rest =>
    let keys := (rest.take n.toNat).map Int.toNat
    let args := (rest.drop n.toNat).map Int.toNat
    return match cmd with
    | 0 => render (makeSubstMap keys (args.map fun i => if i == 0 then .absent else .value i))
    | 1 => render (makeRenameMap keys args)
    | _ => render (some [])
  | _ => throw (IO.userError "invalid substitution map fixture")
