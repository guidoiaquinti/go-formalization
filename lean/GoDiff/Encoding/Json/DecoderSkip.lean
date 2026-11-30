import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.DecoderSkip

open GoLean.Encoding.Json.DecoderSkip

private def readsOf : List Int → IO (List Read)
  | [] => pure []
  | depth :: length :: err :: rest => do
    let reads ← readsOf rest
    pure (⟨⟨depth, length⟩, if err == 0 then none else some err.toNat⟩ :: reads)
  | _ => throw (IO.userError "incomplete token observation")

def main : IO Unit := runTuple fun row => do
  let mode :: targetDepth :: targetLength :: depth :: length :: tail := row
    | throw (IO.userError "missing skip state")
  let events ← readsOf tail
  let initial := ⟨depth, length⟩
  let (final, err) := if mode == 0 then skipUntil initial targetDepth targetLength events
    else if mode == 1 then skipValueRemainder initial events
    else
      let scalar := events.headD ⟨initial, none⟩
      let skip := if mode == 2 then skipValue else skipTextValue
      skip initial targetDepth.toNat scalar events
  return s!"{final.depth} {final.length} {err.getD 0}"
