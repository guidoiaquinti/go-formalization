import GoDiff.Math.Bits.Tuple
import GoLean.Fmt.DoScan

open GoLean.Fmt

private def hex (data : List Nat) : String :=
  let digits := "0123456789abcdef".toList.toArray
  String.ofList (data.flatMap fun byte => [digits[byte/16]!, digits[byte%16]!])

private def snapshot (result : ScanWords) : String :=
  let (values, message) := result
  String.intercalate "," ([toString values.length, message.getD "nil"] ++ values.map hex)

def main : IO Unit := runTuple fun row => do
  let size :: raw := row
    | throw (IO.userError "expected fmt default scan input")
  let text := (raw.take size.toNat).map Int.toNat
  let targets := (raw.drop size.toNat).map fun kind =>
    match kind.toNat with
    | 0 => ScanWordTarget.text
    | 1 => .bytes
    | 2 => .nonPointer
    | _ => .unsupportedPointer
  return String.intercalate "|" ([ssDoScan text false targets, ssDoScan text true targets,
    fscan text targets, fscanln text targets, sscan text targets, sscanln text targets,
    scanStdin text targets, scanlnStdin text targets].map snapshot)
