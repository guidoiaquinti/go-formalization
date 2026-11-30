import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.DecoderFetch

open GoLean.Encoding.Json

def main : IO Unit := runTuple fun row => do
  let [cap, length, base, start, ending, mode] := row
    | throw (IO.userError "expected six decoder fetch fields")
  let reads := if mode == 0 then [([], none), ([122], some "pipe")]
    else if mode == 1 then [([], some "eof")] else [([], some "pipe")]
  let bytes := (List.range length.toNat).map (97 + ·)
  let (status, cap, base, ending, output) :=
    decoderFetch bytes cap.toNat base.toNat start.toNat ending.toNat reads
  return s!"{status} {cap} {base} {ending} {String.ofList (output.map Char.ofNat)}".trimAsciiEnd.toString
