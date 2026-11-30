import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.OptionFlags

open GoLean.Encoding.Json.OptionFlags

def main : IO Unit := runTuple fun row => do
  let [enabled] := row | throw (IO.userError "expected option boolean")
  let on := enabled != 0
  return String.intercalate "|" ([
    stringifyNumbers on, deterministic on, formatNilMapAsNull on, formatNilSliceAsNull on,
    omitZeroStructFields on, matchCaseInsensitiveNames on, rejectUnknownMembers on,
    defaultOptionsV2.1, defaultOptionsV2.2].map toString)
