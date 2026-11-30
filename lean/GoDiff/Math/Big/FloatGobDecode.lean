import GoDiff.Math.Bits.Tuple
import GoLean.Math.Big.FloatGobDecode

open GoLean.Math.Big.FloatGobDecode

def main : IO Unit := runTuple fun row => do
  let width :: seed :: precision :: mode :: bytes := row |
    throw (IO.userError "expected word width, initial state and encoding bytes")
  let initial : State := if seed == 0 then { precision := precision.toNat, mode := mode.toNat } else
    {
      mode := mode.toNat
      precision := precision.toNat
      accuracy := -1
      form := 2
      negative := true
      exponent := 31
      mantissa := 19
      words := 1 }
  let (z, errmsg) := gobDecode width.toNat initial (bytes.map Int.toNat)
  return s!"{z.mode}:{z.accuracy}:{z.form}:{z.negative}:{z.precision}:{z.exponent}:{z.mantissa}:{z.words}|{errmsg}"
