import GoLean.Archive.Zip.LocalCodecs
import GoDiff.Math.Bits.Tuple

open GoLean.Archive.Zip

private def callback (tag : Nat) : Option Nat :=
  if tag == 0 then none else some tag

private def describe (value : Option Nat) : String := toString (value.getD 0)

private def cell : Option (Option Nat) → String
  | none => "absent"
  | some value => "present:" ++ describe value

private def tableResult (table : Option CodecTable) (key other : BitVec 16) : String :=
  match table with
  | none => "nil"
  | some table => s!"{cell (table key)}:{cell (table other)}"

private def lookup : CompressorResult → String
  | .found value => "found:" ++ describe value
  | .nilReceiver => "nil"
  | .typeAssertion => "assert"

def main : IO Unit := runTuple fun row => do
  let [receiver, method, peer, localMode, initial, install, globalMode] := row |
    throw (IO.userError "expected receiver, method IDs, local configuration and package mode")
  let key := BitVec.ofInt 16 method
  let other := BitVec.ofInt 16 peer
  let table : Option CodecTable := if localMode == 0 then none else some (fun k =>
    if k == other then some (some 5)
    else if localMode == 2 && k == key then some (callback initial.toNat) else none)
  let receiver := if receiver == 0 then none else some table
  let registry : BitVec 16 → RegistryCell := fun _ =>
    if globalMode == 0 then .absent else if globalMode == 1 then .typed none
    else if globalMode == 2 then .typed (some 4) else .wrongType
  let decoder := readerRegisterDecompressor receiver key (callback install.toNat)
  let writer := writerRegisterCompressor receiver key (callback install.toNat)
  let prior := writerCompressor receiver registry key
  let after := writerCompressor (writer.map some) registry key
  return s!"{tableResult decoder key other}|{tableResult writer key other}|{lookup (lookupCompressor registry key)}|{lookup prior}:{lookup after}"
