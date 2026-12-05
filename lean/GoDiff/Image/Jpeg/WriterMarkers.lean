import GoDiff.Math.Bits.Tuple
import GoLean.Image.Jpeg.WriterMarkers

open GoLean.Image.Jpeg

private def hex (data : List Nat) : String :=
  let digits := "0123456789abcdef".toList.toArray
  String.ofList (data.flatMap fun byte => [digits[byte/16]!, digits[byte%16]!])

def main : IO Unit := runTuple fun row => do
  let [mode, seed, width, height, components, failure, prefailed, bitCount, buffered] := row
    | throw (IO.userError "expected marker case")
  if mode == 6 then
    return String.intercalate "|" (initHuffmanLUTs.map (fun table =>
      String.intercalate "," (table.toList.map toString)))
  let bytes := fun i : Nat => (seed.toNat+17*i)%256
  let state : MarkerWriter := {
    failure := failure.toNat
    err := prefailed == 1
    bits := BitVec.ofNat 32 ((seed.toNat % 2^buffered.toNat) <<< (32-buffered.toNat))
    buffered := buffered.toNat }
  let result := match mode with
    | 0 => writeMarkerHeader state seed.toNat width
    | 1 => writeDQT state ((List.range 64).map bytes) ((List.range 64).map fun i => bytes (i+64))
    | 2 => writeSOF0 state width height components.toNat
    | 3 => writeDHT state components.toNat
    | 4 => emit state (seed.toNat % 2^bitCount.toNat) bitCount.toNat
    | _ => encoderFlush (encoderWriteByte (encoderWrite state [seed.toNat]) seed.toNat)
  return s!"{result.err}|{result.attempts}|{result.bits.toNat}|{result.buffered}|{hex result.bytes}"
