import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Ecdh.NistString

def main : IO Unit := runTuple fun row => do
  if row == [2] then
    let first := GoLean.Crypto.Ecdh.p256 0
    let second := GoLean.Crypto.Ecdh.p384 1
    let third := GoLean.Crypto.Ecdh.p521 2
    return if first == some 0 && second == some 1 && third == some 2 then "singleton" else "other"
  let name ← match row with
    | [0] => pure none
    | 1 :: bytes => some <$> bytes.mapM (wordInput 8)
    | _ => throw (IO.userError "expected nil receiver or name bytes")
  match GoLean.Crypto.Ecdh.nistCurveString name with
  | .error _ => return "panic"
  | .ok bytes => return String.intercalate " " ("ok" :: bytes.map (fun b => toString b.toNat))
