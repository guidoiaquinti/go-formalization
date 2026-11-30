import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.JoinMarshalers

open GoLean.Encoding.Json

def main : IO Unit := runTuple fun row => do
  let _ :: codes := row | throw (IO.userError "expected marshaler sources")
  let source : Int → Option (MarshalerList String)
    | 1 => some ⟨["skip"], false⟩
    | 2 => some ⟨["a"], false⟩
    | 3 => joinMarshalers [some ⟨["skip"], false⟩, some ⟨["b"], true⟩]
    | _ => none
  let joined := joinMarshalers (codes.map source)
  let fncs := (joined.map (·.callbacks)).getD []
  let skipped := fncs.takeWhile (· == "skip")
  let accepted := (fncs.drop skipped.length).head?
  let calls := String.intercalate "," (skipped ++ accepted.toList)
  return s!"{joined.isNone} {calls}|{accepted.getD "7"}"
