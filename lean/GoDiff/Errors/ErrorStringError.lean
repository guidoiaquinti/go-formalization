import GoDiff.Math.Bits.Tuple
import GoLean.Errors.ErrorStringError

open GoLean.Errors

def main : IO Unit := runTuple fun row => do
  let receiver ← match row with
    | [0] => pure none
    | 1 :: bytes => some <$> bytes.mapM (fun byte => return (← wordInput 8 byte).toNat.toUInt8)
    | _ => throw (IO.userError "expected receiver tag and bytes")
  return match errorStringError receiver with
    | none => "panic"
    | some text => "ok" ++ String.join (text.map fun byte => " " ++ toString byte.toNat)
