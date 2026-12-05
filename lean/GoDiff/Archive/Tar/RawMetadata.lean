import GoDiff.Math.Bits.Tuple
import GoLean.Archive.Tar.RawMetadata

open GoLean.Archive.Tar

private def event (e : RawEvent) : String :=
  let hash := e.bytes.foldl (fun (h : UInt64) b => (h ^^^ b.toUInt64) * 1099511628211) 14695981039346656037
  s!"{e.bytes.length}:{e.count}:{hash}"

private def result (s : RawState) : String :=
  s!"{s.status}:{s.sticky}:{s.remaining}:{s.padding}[{String.intercalate "," (s.events.map event)}]"

def main : IO Unit := runTuple fun row => do
  let [pending, pad, fail, partialCount, size, mode, variant] := row
    | throw (IO.userError "expected raw metadata profile")
  let s : RawState := ⟨pending.toNat, pad.toNat, "ok", "ok", []⟩
  let headerFlag := if variant % 2 == 0 then 48 else 53
  let fileFlag := if variant % 2 == 0 then 120 else 53
  let format := if variant % 3 == 0 then 1 else if variant % 3 == 1 then 4 else 8
  let raw := writerWriteRawHeader s fail.toNat partialCount.toNat size.toNat headerFlag
    (List.replicate 512 (variant.toNat + 1))
  let file := writerWriteRawFile s fail.toNat partialCount.toNat "dir/file" fileFlag format
    (List.replicate size.toNat (variant.toNat + 65))
  let pax := writerWritePAXHeader s fail.toNat partialCount.toNat size.toNat variant.toNat mode.toNat
  return s!"{result raw} | {result file} | {result pax}"
