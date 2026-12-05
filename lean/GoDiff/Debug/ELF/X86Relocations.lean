import GoDiff.Math.Bits.Tuple
import GoLean.Debug.ELF.X86Relocations

open GoLean.Debug.ELF

def main : IO Unit := runTuple fun row => do
  let [value] := row | throw (IO.userError "expected native relocation value")
  return String.intercalate "|" [
    r386String value, r386GoString value, rX8664String value, rX8664GoString value]
