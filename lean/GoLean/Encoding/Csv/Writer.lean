import GoLean.Encoding.Csv.Lexical
import GoLean.Unicode.Utf8.EncodeRune

namespace GoLean.Encoding.Csv

structure CSVWriter where
  comma : Int := 44
  crlf : Bool := false
  pending : List Nat := []
  written : List Nat := []
  err : Bool := false

/-- Go 1.27.0, src/encoding/csv/writer.go:39–44. -/
def newWriter : CSVWriter := {}

private def encodeField (writer : CSVWriter) (field : List Nat) : List Nat :=
  if fieldNeedsQuotes writer.comma field then
    [34] ++ field.flatMap (fun byte =>
      if byte == 34 then [34, 34]
      else if writer.crlf && byte == 13 then []
      else if writer.crlf && byte == 10 then [13, 10]
      else [byte]) ++ [34]
  else field

/-- Go 1.27.0, src/encoding/csv/writer.go:50–120.
Buffered records are modeled for operations that stay within capacity. -/
def writerWrite (writer : CSVWriter) (record : List (List Nat)) : String × CSVWriter :=
  if !validDelim writer.comma then ("delimiter", writer)
  else if writer.err then ("sink", writer)
  else
    let delimiter := (GoLean.Unicode.Utf8.encodeRune [0, 0, 0, 0] writer.comma)
    let bytes := (delimiter.2.take (delimiter.1.getD 0))
    let line := (List.intersperse bytes (record.map (encodeField writer))).flatten
    ("ok", {writer with pending := writer.pending ++ line ++ (if writer.crlf then [13, 10] else [10])})

/-- Go 1.27.0, src/encoding/csv/writer.go:125–127.
Some supplies the accepted prefix length for a sink write that fails. -/
def writerFlush (writer : CSVWriter) (failure : Option Nat) : CSVWriter :=
  if writer.err || writer.pending.isEmpty then writer
  else match failure with
    | none => {writer with written := writer.written ++ writer.pending, pending := []}
    | some count => { writer with
      written := writer.written ++ writer.pending.take count
      pending := writer.pending.drop count
      err := true }

/-- Go 1.27.0, src/encoding/csv/writer.go:131–134. -/
def writerError (writer : CSVWriter) : String := if writer.err then "sink" else "ok"

/-- Go 1.27.0, src/encoding/csv/writer.go:138–146. -/
def writerWriteAll (writer : CSVWriter) (records : List (List (List Nat)))
    (failure : Option Nat) : String × CSVWriter :=
  match records.foldlM (fun acc record =>
    let (result, next) := writerWrite acc record
    if result == "ok" then Except.ok next else Except.error (result, next)) writer with
  | .error result => result
  | .ok next =>
    let flushed := writerFlush next failure
    (writerError flushed, flushed)

theorem newWriter_defaults : newWriter.comma = 44 ∧ newWriter.crlf = false := ⟨rfl, rfl⟩
theorem writerWrite_disabledDelim (writer : CSVWriter) (record : List (List Nat))
    (invalid : validDelim writer.comma = false) :
    writerWrite writer record = ("delimiter", writer) := by simp [writerWrite, invalid]
theorem writerFlush_sticky (writer : CSVWriter) (failure : Option Nat)
    (sticky : writer.err = true) : writerFlush writer failure = writer := by
  simp [writerFlush, sticky]
theorem writerError_initial : writerError newWriter = "ok" := rfl
theorem writerWriteAll_empty (writer : CSVWriter) (failure : Option Nat) :
    writerWriteAll writer [] failure = (writerError (writerFlush writer failure), writerFlush writer failure) := rfl

end GoLean.Encoding.Csv
