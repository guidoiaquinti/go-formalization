import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.GetObjectMembers

def main : IO Unit := runTuple fun row => do
  let [mode, capacity, length] := row | throw (IO.userError "expected mode, capacity, length")
  let selected := if mode == 0 then none
    else if mode == 1 then some none
    else some (some (length.toNat, capacity.toNat))
  let (reused, header) := GoLean.Encoding.Json.getObjectMembers selected
  let (len, cap) := header.getD (0, 0)
  return s!"{reused} {header.isNone} {len} {cap}"
