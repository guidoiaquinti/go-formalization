import GoDiff.Math.Bits.Tuple
import GoLean.Image.Jpeg.WriteBlock

open GoLean.Image.Jpeg

private def hex (data : List Nat) : String :=
  let digits := "0123456789abcdef".toList.toArray
  String.ofList (data.flatMap fun byte => [digits[byte/16]!, digits[byte%16]!])

def main : IO Unit := runTuple fun row => do
  let [mode, seed, table, previous, quality, buffered, failure, prefailed] := row
    | throw (IO.userError "expected JPEG block output case")
  let seed := seed.toNat
  let samples := (List.range 64).map fun i =>
    if mode == 0 then seed % 256
    else if mode == 1 then (if i == seed % 64 then 255 else 128)
    else if mode == 2 then (seed + 17*i) % 256
    else ((seed + i * 139 + i*i*7919) ^^^ (seed >>> (i % 23))) % 256
  let block := (samples.map (BitVec.ofNat 32)).toArray
  let quant := ((List.range 64).map fun i => 1 + (quality.toNat + 19*i*mode.toNat) % 255).toArray
  let s : MarkerWriter := {
    failure := failure.toNat
    err := prefailed == 1
    bits := BitVec.ofNat 32 ((seed % 2^buffered.toNat) <<< (32-buffered.toNat))
    buffered := buffered.toNat }
  let (out,dc,coeff) := writeBlock s block quant table.toNat previous
  let coefficients := String.intercalate "," (coeff.toList.map (fun v => toString v.toInt))
  return s!"{out.err}|{out.attempts}|{out.bits.toNat}|{out.buffered}|{hex out.bytes}|{dc}|{coefficients}"
