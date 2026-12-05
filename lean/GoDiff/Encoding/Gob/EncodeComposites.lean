import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Gob.EncodeComposites

open GoLean.Encoding.Gob

private def hex (data : List Nat) : String :=
  let digit (n : Nat) := Char.ofNat (if n < 10 then 48+n else 87+n)
  String.ofList (data.flatMap fun b => [digit (b / 16),digit (b % 16)])

def main : IO Unit := runTuple fun row => do
  let mode :: hasPtr :: send :: a :: b :: c :: values := row |
    throw (IO.userError "incomplete composite profile")
  let scalar := if mode == 2 then none else some a
  let ptr := if hasPtr == 1 then some b else none
  let direct := match encodeReflectValue [9] scalar (send == 1) with
    | .error e => e
    | .ok bytes => hex bytes
  let entries := values.zipIdx.map fun (v, i) => (Int.ofNat i-1,v)
  let array := values.map some
  let arrayValues := if mode == 2 then array ++ [none] else array
  let (arrayBytes, failed) := encoderEncodeArray [9] arrayValues
  return String.intercalate "|" [
    hex (encoderEncodeSingle [9] scalar), hex (encoderEncodeStruct [9] a ptr c),
    s!"{failed}:{hex arrayBytes}", hex (encoderEncodeMap [9] entries), direct]
