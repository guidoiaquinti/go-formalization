import GoDiff.Math.Bits.Tuple
import GoLean.Fmt.HandleMethods

open GoLean.Fmt

def main : IO Unit := runTuple fun row => do
  let [kind, verb, flags] := row
    | throw (IO.userError "expected fmt method dispatch input")
  let methods : PrintMethods := match kind.toNat with
    | 1 => ⟨false, false, false, true, "fmt.goleanString"⟩
    | 2 => ⟨false, false, true, true, "fmt.goleanError"⟩
    | 3 => ⟨false, true, true, true, "fmt.goleanGoString"⟩
    | 4 => ⟨true, true, true, true, "fmt.goleanAllMethods"⟩
    | 5 => ⟨true, false, false, false, "fmt.goleanFormatter"⟩
    | _ => ⟨false, false, false, false, "int"⟩
  let bit := flags.toNat.testBit
  let (handled, output) := ppHandleMethods methods (Char.ofNat verb.toNat) (bit 0) (bit 1) (bit 2)
  let hexDigits := "0123456789abcdef".toList.toArray
  let hex := String.ofList ((58 :: output).flatMap fun byte => [hexDigits[byte/16]!, hexDigits[byte%16]!])
  return toString handled ++ "," ++ hex
