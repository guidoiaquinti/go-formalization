import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Csv.Records

open GoLean.Encoding.Csv

private def render (record : Fields) : String :=
  String.intercalate ";" (record.map (fun field => "[" ++ String.intercalate "," (field.map toString) ++ "]"))

def main : IO Unit := runTuple fun row => do
  let comma :: comment :: trim :: lazy :: expected :: raw := row | throw (IO.userError "expected options")
  let config : RecordReader := ⟨newReader (raw.map Int.toNat), comma, comment, trim == 1, lazy == 1, expected⟩
  let (record, positions, status, next) := readerRead config
  let positions := (List.range positions.length).map fun idx =>
    match readerFieldPos positions (Int.ofNat idx) with
    | some (line, column) => s!"{line}:{column}"
    | none => "panic"
  let (records, allStatus) := readerReadAll config
  return s!"{render record}|{String.intercalate "," positions}|{status}|{next.source.offset}|{next.expected}|{allStatus}|{String.intercalate "/" (records.map render)}"
