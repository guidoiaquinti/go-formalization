import GoDiff.Math.Bits.Tuple
import GoLean.Go.Doc.ImportGroupStarts

open GoLean.Go.Doc

private def specimens (width : Nat) (identity : Nat) :
    List Int → IO (List (ImportGroupSpec width))
  | [] => pure []
  | hasPos :: pos :: hasEnd :: ending :: commentMode :: commentEnd :: rest => do
    let row : ImportGroupSpec width := ⟨identity,
      if hasPos == 1 then some (BitVec.ofInt width pos) else none,
      if hasEnd == 1 then some (BitVec.ofInt width ending) else none,
      if commentMode == 0 then none
      else some (if commentMode == 1 then some (BitVec.ofInt width commentEnd) else none)⟩
    return row :: (← specimens width (identity + 1) rest)
  | _ => throw (IO.userError "incomplete import endpoints")

def main : IO Unit := runTuple fun row => do
  let width :: rest := row | throw (IO.userError "missing native width")
  let imports ← specimens width.toNat 1 rest
  let helper := match findImportGroupStarts1 width.toNat imports with
    | .error () => "panic"
    | .ok none => "nil"
    | .ok (some specs) => "ok:" ++ String.intercalate "," (specs.map (toString ∘ ImportGroupSpec.identity))
  let positionsResult := match findImportGroupStarts width.toNat imports with
    | .error () => "panic"
    | .ok positions => "ok:" ++ String.intercalate "," (positions.map (toString ∘ BitVec.toInt))
  return helper ++ "|" ++ positionsResult
