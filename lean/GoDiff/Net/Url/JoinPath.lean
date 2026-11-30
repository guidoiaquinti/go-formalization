import GoLean.Net.Url.JoinPath
import GoDiff.Math.Bits.Tuple

open GoLean.Net.Url

private def unpack : List Int → IO (List (List (BitVec 8)))
  | [] => pure []
  | length :: rest => do
    let field ← (rest.take length.toNat).mapM (wordInput 8)
    return field :: (← unpack (rest.drop length.toNat))
termination_by row => row.length
decreasing_by
  simp
  omega

private def wire (bytes : List (BitVec 8)) : String :=
  String.intercalate "," (bytes.map (toString ∘ BitVec.toNat))

def main : IO Unit := runTuple fun row => do
  let path :: raw :: elements ← unpack row | throw (IO.userError "expected URL path fields")
  let some (result, some part) := urlJoinPathResult (some ⟨path, raw⟩) elements
    | throw (IO.userError "unexpected missing result")
  let some joinedURL := urlJoinPath (some ⟨path, raw⟩) elements
    | throw (IO.userError "unexpected missing URL")
  let status := match result with
    | .ok _ => "ok"
    | .error (.escape bytes) => "escape:" ++ wire bytes
    | .error (.host byte) => s!"host:{byte.toNat}"
  return String.intercalate "|" [status, wire part.decoded, wire part.raw, wire joinedURL.decoded, wire joinedURL.raw]
