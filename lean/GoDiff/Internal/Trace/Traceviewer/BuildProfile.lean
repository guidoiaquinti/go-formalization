import GoDiff.Math.Bits.Tuple
import GoLean.Internal.Trace.Traceviewer.BuildProfile

open GoLean.Internal.Trace.Traceviewer

private def names : Array String := #["", "a", "ab", "bc", "c", "main", "trace.go"]

private def frames : List Int → List ProfileFrame
  | pc :: file :: fn :: line :: rest =>
    ⟨pc.toNat.toUInt64, names[file.toNat]!, names[fn.toNat]!, line.toNat.toUInt64⟩ :: frames rest
  | _ => []

private def records : Nat → List Int → List ProfileRecord
  | n + 1, count :: duration :: size :: rest =>
    ⟨frames (rest.take (size.toNat * 4)), count.toNat.toUInt64, duration⟩ ::
      records n (rest.drop (size.toNat * 4))
  | _, _ => []

def main : IO Unit := runTuple fun row => do
  let count :: rest := row | throw (IO.userError "expected profile records")
  let p := buildProfile (records count.toNat rest)
  let types := String.intercalate ";" (p.sampleTypes.map fun (name, unit) => name ++ ":" ++ unit)
  let functions := String.intercalate ";" (p.functions.map fun f => s!"{f.id}:{f.file}:{f.name}")
  let locations := String.intercalate ";" (p.locations.map fun l => s!"{l.id}:{l.address}:{l.functionId}:{l.line}")
  let samples := String.intercalate ";" (p.samples.map fun s =>
    s!"{s.count}:{s.time}:{String.intercalate "," (s.locations.map toString)}")
  return s!"{p.period}:{p.periodType.1}:{p.periodType.2}|{types}|{functions}|{locations}|{samples}"
