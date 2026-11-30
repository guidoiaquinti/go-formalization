import GoLean.Encoding.Json.LegacyOptions
import GoDiff.Math.Bits.Tuple

open GoLean.Encoding.Json

def main : IO Unit := runTuple fun row => do
  let [bit] := row | throw (IO.userError "expected boolean")
  let value := bit != 0
  let options := [
    callMethodsWithLegacySemantics value, formatByteArrayAsArray value,
    formatBytesWithLegacySemantics value, formatDurationAsNano value,
    matchCaseSensitiveDelimiter value, mergeWithLegacySemantics value,
    omitEmptyWithLegacySemantics value, parseBytesWithLooseRFC4648 value,
    parseTimeWithLooseRFC3339 value, reportErrorsWithLegacySemantics value,
    stringifyWithLegacySemantics value, unmarshalAnyWithRawNumber value,
    unmarshalArrayFromAnyLength value, defaultOptionsV1.1, defaultOptionsV1.2]
  return String.intercalate ":" (options.map toString)
