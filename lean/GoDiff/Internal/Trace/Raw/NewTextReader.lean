import GoDiff.Math.Bits.Tuple
import GoLean.Internal.Trace.Raw.NewTextReader

open GoLean.Internal.Trace.Raw

def main : IO Unit := runTuple fun row => do
  let failed :: bytes := row | throw (IO.userError "expected scanner status and line bytes")
  let lines := (bytes.foldl (fun (complete, current) byte =>
    if byte == -1 then (current.reverse :: complete, [])
    else (complete, byte.toNat :: current)) ([], [])).1.reverse
  let (code, version, rest) := newTextReader (failed != 0) lines
  return s!"{code} {version.toNat} {rest.length}"
