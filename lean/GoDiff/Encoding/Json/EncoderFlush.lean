import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.EncoderFlush

open GoLean.Encoding.Json

def main : IO Unit := runTuple fun row => do
  let profile :: last :: depth :: offset :: capacity :: omitNL :: bytes := row
    | throw (IO.userError "missing flush metadata")
  let last ← wordInput 64 last
  let writer : FlushWriter :=
    if profile == 0 then .absent else if profile == 4 then .buffer
    else .ordinary fun body =>
      if profile == 2 then (0, true)
      else if profile == 3 then (min body.length 2, true)
      else (body.length, false)
  let result := encoderFlush writer last depth.toNat offset.toNat capacity.toNat
    (omitNL != 0) (bytes.map Int.toNat)
  let render := fun bs : List Nat => String.intercalate "," (bs.map toString)
  return s!"{result.offset} {result.failed} {result.grew}|{render result.pending}|{render result.sent}"
