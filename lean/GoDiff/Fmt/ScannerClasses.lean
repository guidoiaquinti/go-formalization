import GoDiff.Math.Bits.Tuple
import GoLean.Fmt.ScannerClasses

open GoLean.Fmt

def main : IO Unit := runTuple fun row => do
  let rune :: bytes := row
    | throw (IO.userError "expected fmt scanner classification input")
  let data := bytes.map Int.toNat
  let (digit, ok) := scanHexDigit rune
  return String.intercalate "," [toString (scanIsSpace rune), toString (scanNotSpace rune),
    toString (scanIndexRune data rune), toString (scanHasX data), toString digit, toString ok]
