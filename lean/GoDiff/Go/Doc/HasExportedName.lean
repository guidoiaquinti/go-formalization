import GoDiff.Math.Bits.Tuple
import GoLean.Go.Doc.HasExportedName

open GoLean.Go.Doc

private def parseNames : List Int → IO (List (Option IdentifierName))
  | [] => pure []
  | -1 :: rest => (none :: ·) <$> parseNames rest
  | len :: rest => do
    if len < 0 || rest.length < len.toNat then throw (IO.userError "invalid name length")
    let bytes ← (rest.take len.toNat).mapM (wordInput 8)
    let names ← parseNames (rest.drop len.toNat)
    return some (bytes.map BitVec.toNat) :: names
  termination_by row => row.length
  decreasing_by all_goals (simp_wf <;> (try simp) <;> omega)

def main : IO Unit := runTuple fun row => do
  let _kind :: names := row | throw (IO.userError "missing slice kind")
  match hasExportedName (← parseNames names) with
  | .error () => return "panic"
  | .ok value => return toString value
