import GoDiff.Math.Bits.Tuple
import GoLean.Internal.Trace.Raw.NextLine

open GoLean.Internal.Trace.Raw

private def lines (bytes : List Int) : List (List Nat) :=
  (bytes.foldl (fun (complete, current) byte =>
    if byte == -1 then (current.reverse :: complete, [])
    else (complete, byte.toNat :: current)) ([], [])).1.reverse

def main : IO Unit := runTuple fun row => do
  let failed :: bytes := row | throw (IO.userError "expected scanner status and line bytes")
  let (result, rest) := nextLine (failed != 0) (lines bytes)
  let suffix := s!"|{rest.length}"
  return match result with
    | .eof => "eof" ++ suffix
    | .scannerError => "error" ++ suffix
    | .line text => String.intercalate "," (text.map toString) ++ suffix
