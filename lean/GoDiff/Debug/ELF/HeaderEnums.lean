import GoDiff.Math.Bits.Tuple
import GoLean.Debug.ELF.HeaderEnums

open GoLean.Debug.ELF

def main : IO Unit := runTuple fun row => do
  let [n] := row | throw (IO.userError "expected one byte")
  let value := UInt8.ofNat n.toNat
  return String.intercalate "|" [
    classString value, classGoString value, dataString value, dataGoString value,
    osabiString value, osabiGoString value, versionString value, versionGoString value]
