import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.CheckerSingleIndex

open GoLean.Go.Types.CheckerSingleIndex

private def decode : List Int → Option (List Index)
  | [] => some []
  | id :: start :: finish :: rest => do
    let tail ← decode rest
    return ⟨id.toNat, ⟨start.toNat, finish.toNat⟩⟩ :: tail
  | _ => none

def main : IO Unit := runTuple fun row => do
  let start :: finish :: rest := row | throw (IO.userError "incomplete single-index profile")
  let some indices := decode rest | throw (IO.userError "invalid index list profile")
  let (result, diagnostic) := checkerSingleIndex ⟨start.toNat, finish.toNat⟩ indices
  let suffix := match diagnostic with
    | none => ""
    | some (.emptyIndexList span) => s!":empty@{span.start}:{span.start}:{span.finish}"
    | some (.additionalIndex span) => s!":additional@{span.start}:{span.start}:{span.finish}"
  return toString ((result.map Index.identity).getD 0) ++ suffix
