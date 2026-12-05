import GoDiff.Math.Bits.Tuple
import GoLean.Net.Http.ASCII

open GoLean.Net.Http.ASCII

def main : IO Unit := runTuple fun row => do
  let _length :: bytes := row | throw (IO.userError "expected length and bytes")
  let bytes := bytes.map Int.toNat
  let folded := bytes.map lower
  let compares := [equalFold bytes folded, equalFold bytes bytes.reverse,
    equalFold bytes (0 :: bytes), equalFold (bytes.take 1) (bytes.drop 1)]
  let lowered := (toLower bytes).elim ["false"] fun result => "true" :: result.map toString
  return String.intercalate " " ([toString (isASCII bytes), toString (isPrint bytes)] ++
    folded.map toString ++ compares.map toString ++ lowered)
