import GoDiff.Math.Bits.Tuple
import GoLean.Internal.Trace.Raw.TextReaderReadEvent

open GoLean.Internal.Trace.Raw

private def bytes (s : String) : List Nat := s.toUTF8.data.toList.map UInt8.toNat

private def lookup (name : List Nat) : Option TextEventSpec :=
  if name == bytes "Stack" then some ⟨3, ["id", "nframes"].map bytes, true, false⟩
  else if name == bytes "String" then some ⟨5, ["id"].map bytes, false, true⟩
  else if name == bytes "Frequency" then some ⟨8, ["freq"].map bytes, false, false⟩
  else none

def main : IO Unit := runTuple fun row => do
  let width :: failed :: row := row | throw (IO.userError "expected int width, error flag, and lines")
  let lines := (row.foldl (fun (complete, current) byte =>
    if byte == -1 then (current.reverse :: complete, [])
    else (complete, byte.toNat :: current)) ([], [])).1.reverse
  let (result, rest) := textReaderReadEvent width.toNat (failed != 0) 26 lookup lines
  let outcome := match result with
    | .error code => s!"error:{code}"
    | .ok event =>
      let args := String.intercalate "," (event.args.map toString)
      let data := event.data.map (fun (values : List Nat) => String.intercalate "," (values.map toString))
      s!"ok:{event.version}:{event.kind}:{args}:{data.getD "-"}"
  return s!"{outcome}|{rest.length}"
