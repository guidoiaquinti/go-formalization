import GoDiff.Math.Bits.Tuple
import GoLean.Go.Doc.HasIota

open GoLean.Go.Doc

private def parseNodes : List Int → IO (List (Option IotaIdent))
  | [] => pure []
  | -1 :: rest => (none :: ·) <$> parseNodes rest
  | flag :: len :: rest => do
    if !(flag == 0 || flag == 1) || len < 0 || rest.length < len.toNat then
      throw (IO.userError "invalid projected identifier")
    let bytes ← (rest.take len.toNat).mapM (wordInput 8)
    let nodes ← parseNodes (rest.drop len.toNat)
    return some ⟨bytes.map (UInt8.ofNat ∘ BitVec.toNat), flag == 1⟩ :: nodes
  | _ => throw (IO.userError "missing identifier name length")
  termination_by row => row.length
  decreasing_by all_goals (simp_wf <;> (try simp) <;> omega)

def main : IO Unit := runTuple fun row => do
  return toString (hasIota (← parseNodes row))
