import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Csv.ReaderLines

open GoLean.Encoding.Csv

def main : IO Unit := runTuple fun row => do
  let start :: line :: column :: kind :: bytes := row | throw (IO.userError "expected error fields and source")
  let cause := if kind == 0 then ParseCause.fieldCount
    else .other (if kind == 1 then "bare \" in non-quoted-field" else "<nil>")
  let err : CSVParseError := ⟨start, line, column, cause⟩
  let unwrapped := match parseErrorUnwrap err with
    | .fieldCount => "wrong number of fields"
    | .other message => message
  let fresh := newReader (bytes.map Int.toNat)
  let (chunks, _) := (List.range 4).foldl (fun (chunks, state) _ =>
    let (bytes, eof, next) := readerReadLine state
    let line := String.intercalate "," (bytes.map toString)
    (s!"{line}:{eof}:{next.line}:{readerInputOffset next}" :: chunks, next)) (([] : List String), fresh)
  return String.intercalate "|" ([toString fresh.comma, parseErrorError err, unwrapped] ++ chunks.reverse)
