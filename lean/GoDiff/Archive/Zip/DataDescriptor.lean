import GoLean.Archive.Zip.DataDescriptor
import GoDiff.Math.Bits.Tuple

open GoLean.Archive.Zip

private def status : DescriptorStatus → String
  | .ok => "0"
  | .eof => "1"
  | .unexpectedEOF => "2"
  | .injected => "3"
  | .checksum => "4"

def main : IO Unit := runTuple fun row => do
  match row.map Int.toNat with
  | 0 :: err :: crc :: bytes =>
      let terminal := if err == 1 then .eof else if err == 2 then .unexpectedEOF else .injected
      let (consumed, result) := readDataDescriptor bytes crc terminal
      return s!"{consumed}|{status result}"
  | [1, enabled, crc, compressed, uncompressed, largeCompressed, largeUncompressed, err] =>
      let (output, result) := writeDataDescriptor (enabled != 0) crc compressed uncompressed
        largeCompressed largeUncompressed err
      let packet := output.map (fun bytes => String.intercalate "," (bytes.map toString))
      return s!"{packet.getD "skip"}|{result}"
  | _ => throw (IO.userError "invalid descriptor row")
