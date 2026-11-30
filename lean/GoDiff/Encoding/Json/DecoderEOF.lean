import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.DecoderEOF

open GoLean.Encoding.Json.DecoderEOF

def main (args : List String) : IO Unit := runTuple fun row => do
  let [buffer, next, err] := row | throw (IO.userError "expected buffered byte, read byte, and error")
  let buffered := if buffer < 0 then [] else [buffer.toNat]
  let reads := if err < 0 then [] else [(if next < 0 then [] else [next.toNat], err.toNat)]
  let result := match checkEOF buffered reads with
    | .endOfInput => 0
    | .data => 1
    | .readError => 2
  if args == ["whitespace"] then
    return s!"{(consumeWhitespace buffered reads).1} {result}"
  if args == ["at"] then
    return match checkEOFAt 11 2 ([48, 120] ++ buffered) reads with
      | none => "eof"
      | some (.trailingData offset) => s!"data {offset}"
      | some .readError => "read-error"
  return s!"{atEOF buffered reads} {result}"
