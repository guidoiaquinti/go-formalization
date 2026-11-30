import GoDiff.Math.Bits.Tuple
import GoLean.Archive.Zip.RegisterInit

open GoLean.Archive.Zip

def main : IO Unit := runTuple fun row => do
  let [method] := row | throw (IO.userError "expected one method")
  let (compressors, decompressors) := initZipRegistries
  let identify (table : List (Nat × InitialZipCodec)) :=
    ((table.lookup method.toNat).map InitialZipCodec.code).getD 0
  return s!"{identify compressors}:{identify decompressors}"
