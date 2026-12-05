import GoDiff.Math.Bits.Tuple
import GoLean.Fmt.FormatString

def main : IO Unit := runTuple fun row => do
  let [flags, w, wp, p, pp, verb] := row | throw (IO.userError "expected format directive")
  let selected := (List.range 5).map fun i => flags.toNat.testBit i
  let out := GoLean.Fmt.formatString selected (if wp == 1 then some w else none)
    (if pp == 1 then some p else none) verb
  let digits := "0123456789abcdef".toList.toArray
  return String.ofList (out.flatMap fun byte => [digits[byte/16]!, digits[byte%16]!])
