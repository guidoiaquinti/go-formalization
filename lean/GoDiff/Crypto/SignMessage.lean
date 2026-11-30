import GoLean.Crypto.SignMessage
import GoDiff.Math.Bits.Tuple

open GoLean.Crypto.SignMessage

private def evaluate (width : Nat) (row : List Int) : IO String := do
  let direct :: linked :: hash :: faultCode :: length :: data := row
    | throw (IO.userError "expected signing configuration and byte arrays")
  let id ← wordInput width hash
  let options : Array Fault :=
    #[.none, .options, .constructor, .write, .sum, .signing, .writeError, .signingError, .nilHasher]
  let some fault := options[faultCode.toNat]? | throw (IO.userError "invalid fault")
  let bytes ← data.mapM fun byte => (·.toNat) <$> wordInput 8 byte
  let outcome := signMessage ⟨direct == 1, id, linked == 1, fault,
    bytes.take length.toNat, bytes.drop length.toNat⟩
  return String.intercalate ";" outcome.events ++ "#" ++ outcome.result ++ "#" ++ hashUnavailableError id

def main : IO Unit := runTuple fun row => do
  match row with
  | 32 :: rest => evaluate 32 rest
  | 64 :: rest => evaluate 64 rest
  | _ => throw (IO.userError "expected native word width")
