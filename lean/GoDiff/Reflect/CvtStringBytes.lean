import GoDiff.Math.Bits.Tuple
import GoLean.Reflect.CvtStringBytes

def main : IO Unit := runTuple fun row => do
  let target :: readOnly :: bytes := row
    | throw (IO.userError "expected target, read-only flag, and string bytes")
  let source ← bytes.mapM (fun byte => return (← wordInput 8 byte).toNat.toUInt8)
  let result := GoLean.Reflect.cvtStringBytes source target.toNat (readOnly == 1)
  let metadata := s!"{result.target} {result.readOnly.toNat} {result.addressable.toNat} {result.isNil.toNat}"
  return metadata ++ String.join (result.bytes.map fun byte => " " ++ toString byte.toNat)
