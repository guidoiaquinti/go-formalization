import GoLean.Encoding.Json.NumericTokenAccessors
import GoDiff.Math.Bits.Tuple

open GoLean.Encoding.Json
open NumericTokenAccessors

private def encode (bytes : List Nat) : String := String.intercalate "," (bytes.map toString)

private def showObservation (format : α → String) : Observation α → String
  | .ok (value, issue) => format value ++ ":" ++ encode (issue.getD [])
  | .error issue => "panic:" ++ encode issue

private def showAppend : Except (List Nat) (List Nat) → String
  | .ok bytes => encode bytes
  | .error issue => "panic:" ++ encode issue

def main : IO Unit := runTuple fun row => do
  let kind :: data :: flags :: raw := row | throw (IO.userError "expected numeric token accessor row")
  let word ← wordInput 64 data
  let bytes ← raw.mapM fun byte => (·.toNat) <$> wordInput 8 byte
  let token := match kind.toNat with
    | 0 => NumericTokenRepresentation.floatToken word
    | 1 => NumericTokenRepresentation.float32Token (word.truncate 32)
    | 2 => ValueTokens.intToken word
    | 3 => ValueTokens.uintToken word
    | 4 => NumericTokenRepresentation.rawToken bytes
    | 5 => { raw := some ⟨bytes, 0, false⟩ }
    | 6 => ValueTokens.stringToken bytes
    | _ => {}
  let dst := [112, 0, 255]
  return String.intercalate "|" [
    showObservation (fun w => toString w.toNat) (tokenFloat token),
    showObservation (fun w => toString w.toNat) (tokenFloat32 token),
    showObservation (fun w => toString w.toNat) (tokenFloatAt token 32),
    showObservation toString (tokenInt token),
    showObservation toString (tokenUint token),
    showAppend (appendNumber token dst (flags % 2 == 1) (flags ≥ 2))]
