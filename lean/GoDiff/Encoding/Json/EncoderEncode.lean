import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.EncoderEncode

open GoLean.Encoding.Json

def main : IO Unit := runTuple fun row => do
  let [start, flags, fail] := row | throw (IO.userError "expected encoding scenario")
  let encode (part : Int) : Except String (List Nat) :=
    if part == 0 && flags == 1 then .error "marshal"
    else if part == 0 && flags == 2 then .ok [91, 49, 93]
    else .ok [49 + part.toNat]
  let write (fails : Bool) (log data : List Nat) :=
    (log ++ data, if fails then some "write" else none)
  let format := if flags == 2 then some fun b =>
    if b == [91, 49, 93] then .ok [91, 10, 62, 45, 49, 10, 62, 93]
    else .error "format"
    else none
  let (log, cached, first) := encoderEncode
    (if start == 1 then some "write" else none) (encode 0) format (write (fail == 1)) []
  let (log, _, second) := encoderEncode cached (encode 1) none (write false) log
  return s!"{first.getD "ok"} {second.getD "ok"}|{String.intercalate "," (log.map toString)}"
