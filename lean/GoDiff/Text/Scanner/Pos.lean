import GoDiff.Math.Bits.Tuple
import GoLean.Text.Scanner.Pos

open GoLean.Text.Scanner

def main : IO Unit := runTuple fun row => do
  let offset :: srcPos :: lastCharLen :: line :: column :: lastLineLen :: filename := row
    | throw (IO.userError "expected scanner state")
  let p := pos ⟨filename.map (fun x => x.toNat.toUInt8), offset.toInt64, srcPos.toInt64,
                lastCharLen.toInt64, line.toInt64, column.toInt64, lastLineLen.toInt64⟩
  return String.intercalate " " <|
    [p.offset.toInt, p.line.toInt, p.column.toInt].map toString ++
    p.filename.map (fun x => toString x.toNat)
