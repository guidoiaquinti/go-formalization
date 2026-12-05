import GoDiff.Math.Bits.Tuple
import GoLean.Fmt.DoScanf

open GoLean.Fmt

private def hex (data : List Nat) : String :=
  let digits := "0123456789abcdef".toList.toArray
  String.ofList (data.flatMap fun byte => [digits[byte/16]!, digits[byte%16]!])

private def snapshot (result : ScanWords) : String :=
  let (values, message) := result
  String.intercalate "," ([toString values.length, hex ((message.getD "").toUTF8.data.toList.map UInt8.toNat)] ++
    values.map hex)

def main : IO Unit := runTuple fun row => do
  let count :: length :: _mode :: raw := row
    | throw (IO.userError "expected fmt formatted scan input")
  let format := (raw.take length.toNat).map Int.toNat
  let input := (raw.drop length.toNat).map Int.toNat
  let n := count.toNat
  return String.intercalate "|" ([ssDoScanf format input n, fscanf format input n,
    sscanf format input n, scanfStdin format input n].map snapshot)
