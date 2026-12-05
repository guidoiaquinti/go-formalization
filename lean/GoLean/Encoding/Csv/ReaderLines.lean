namespace GoLean.Encoding.Csv

structure LineReader where
  input : List Nat
  comma : Nat := 44
  line : Nat := 0
  offset : Nat := 0

/-- Go 1.27.0, src/encoding/csv/reader.go:181–186. -/
def newReader (input : List Nat) : LineReader := {input}

def readerInputOffset (state : LineReader) : Nat := state.offset

/-- Go 1.27.0, src/encoding/csv/reader.go:255–281.
A finite byte source ending in EOF, with buffered fragment assembly abstracted. -/
def readerReadLine (state : LineReader) : List Nat × Bool × LineReader :=
  let (content, rest) := state.input.span (· != 10)
  let terminated := !rest.isEmpty
  let size := content.length + if terminated then 1 else 0
  let normalized := if content.getLast? == some 13 then content.dropLast else content
  (normalized ++ (if terminated then [10] else []), size == 0,
    {state with input := rest.drop 1, line := state.line + 1, offset := state.offset + size})

inductive ParseCause where
  | fieldCount
  | other (message : String)

structure CSVParseError where
  startLine : Int
  line : Int
  column : Int
  cause : ParseCause

def parseErrorUnwrap (err : CSVParseError) : ParseCause := err.cause

/-- Go 1.27.0, src/encoding/csv/reader.go:74–83. -/
def parseErrorError (err : CSVParseError) : String :=
  match err.cause with
  | .fieldCount => s!"record on line {err.line}: wrong number of fields"
  | .other message =>
    let position := s!"parse error on line {err.line}, column {err.column}: {message}"
    if err.startLine == err.line then position else s!"record on line {err.startLine}; {position}"

theorem newReader_comma (input : List Nat) : (newReader input).comma = 44 := rfl
theorem readerInputOffset_initial (input : List Nat) : readerInputOffset (newReader input) = 0 := rfl
theorem readerReadLine_crlf : (readerReadLine (newReader [13, 10])).1 = [10] := rfl
theorem parseErrorError_fieldCount (start line column : Int) :
    parseErrorError ⟨start, line, column, .fieldCount⟩ =
      s!"record on line {line}: wrong number of fields" := rfl
theorem parseErrorUnwrap_cause (start line column : Int) (cause : ParseCause) :
    parseErrorUnwrap ⟨start, line, column, cause⟩ = cause := rfl

end GoLean.Encoding.Csv
