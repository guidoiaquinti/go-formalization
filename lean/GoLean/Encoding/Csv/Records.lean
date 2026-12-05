import GoLean.Encoding.Csv.Lexical
import GoLean.Encoding.Csv.ReaderLines
import GoLean.Unicode.Utf8.AppendRune

namespace GoLean.Encoding.Csv

structure RecordReader where
  source : LineReader
  comma : Int
  comment : Int
  trim : Bool
  lazyQuotes : Bool
  expected : Int

abbrev Fields := List (List Nat)
abbrev FieldPosition := Nat × Nat
abbrev RecordResult := Fields × List FieldPosition × String × RecordReader

private def skipLines (comment : Int) (source : LineReader) : Nat → List Nat × Bool × LineReader
  | 0 => ([], true, source)
  | fuel + 1 =>
    let (line, eof, next) := readerReadLine source
    if eof then ([], true, next)
    else if line.length == lengthNL line || (comment != 0 && Int.ofNat (nextRune line) == comment) then
      skipLines comment next fuel
    else (line, false, next)

private def leadingSpace (bytes : List Nat) : Nat → Nat
  | 0 => 0
  | fuel + 1 =>
    let (rune, width) := GoLean.Unicode.Utf8.decodeRune bytes
    if !bytes.isEmpty && GoLean.Unicode.Classification.isSpace (Int.ofNat rune) then
      width + leadingSpace (bytes.drop width) fuel
    else 0

private def splitDelimiter (delimiter : List Nat) : List Nat → List Nat × Option (List Nat)
  | [] => ([], none)
  | b :: rest =>
    if (b :: rest).take delimiter.length == delimiter then ([], some ((b :: rest).drop delimiter.length))
    else let (field, next) := splitDelimiter delimiter rest; (b :: field, next)

private structure ParseState where
  source : LineReader
  line : List Nat
  position : FieldPosition
  fields : Fields := []
  positions : List FieldPosition := []

private def save (state : ParseState) (field : List Nat) (position : FieldPosition) : ParseState :=
  {state with fields := field :: state.fields, positions := position :: state.positions}

private def advance (state : ParseState) (amount : Nat) : ParseState :=
  {state with line := state.line.drop amount, position := (state.position.1, state.position.2 + amount)}

private def parseProblem (kind : String) (start line column : Nat) : String :=
  s!"{kind}:{start}:{line}:{column}"

private def parse (config : RecordReader) (delimiter : List Nat) (start : Nat)
    (state : ParseState) (quoted : Option (List Nat × FieldPosition)) : Nat → ParseState × String
  | 0 => (state, "fuel")
  | fuel + 1 =>
    match quoted with
    | none =>
      let state := if config.trim then
        let amount := leadingSpace state.line state.line.length
        let next := advance state amount
        if next.line.isEmpty then
          {next with position := (next.position.1, next.position.2 - lengthNL state.line)}
        else next
      else state
      if state.line.head? == some 34 then
        parse config delimiter start (advance state 1) (some ([], state.position)) fuel
      else
        let (raw, next) := splitDelimiter delimiter state.line
        let field := if next.isNone then raw.take (raw.length - lengthNL raw) else raw
        let quoteIndex := (field.takeWhile (· != 34)).length
        if !config.lazyQuotes && quoteIndex < field.length then
          (state, parseProblem "bare" start state.source.line (state.position.2 + quoteIndex))
        else
          let state := save state field state.position
          if next.isNone then (state, "ok")
          else parse config delimiter start (advance state (raw.length + delimiter.length)) none fuel
    | some (acc, first) =>
      let copy := state.line.takeWhile (· != 34)
      if copy.length < state.line.length then
        let data := acc ++ copy
        let next := advance state (copy.length + 1)
        if next.line.head? == some 34 then
          parse config delimiter start (advance next 1) (some (data ++ [34], first)) fuel
        else if next.line.take delimiter.length == delimiter then
          parse config delimiter start (advance (save next data first) delimiter.length) none fuel
        else if next.line.length == lengthNL next.line then (save next data first, "ok")
        else if config.lazyQuotes then
          parse config delimiter start next (some (data ++ [34], first)) fuel
        else (next, parseProblem "quote" start next.source.line (next.position.2 - 1))
      else if !state.line.isEmpty then
        let (line, _, source) := readerReadLine state.source
        let position := if line.isEmpty then (state.position.1, state.position.2 + copy.length)
          else (state.position.1 + 1, 1)
        let next := {state with source := source, line := line, position := position}
        parse config delimiter start next (some (acc ++ copy, first)) fuel
      else if config.lazyQuotes then (save state acc first, "ok")
      else (state, parseProblem "quote" start state.position.1 state.position.2)

/-- Go 1.27.0, src/encoding/csv/reader.go:297–467.
Models a finite source ending at EOF. Storage reuse is abstracted. -/
def readerReadRecord (config : RecordReader) : RecordResult :=
  if config.comma == config.comment || !validDelim config.comma ||
      (config.comment != 0 && !validDelim config.comment) then
    ([], [], "delimiter", config)
  else
    let (line, eof, source) := skipLines config.comment config.source (config.source.input.length + 1)
    if eof then ([], [], "EOF", {config with source})
    else
      let start := source.line
      let delimiter := GoLean.Unicode.Utf8.appendRune [] config.comma
      let state : ParseState := ⟨source, line, (start, 1), [], []⟩
      let (state, err) := parse config delimiter start state none (3 * config.source.input.length + 3)
      let count := Int.ofNat state.fields.length
      let status := if err == "ok" && config.expected > 0 && count != config.expected
        then parseProblem "count" start start 1 else err
      (state.fields.reverse, state.positions.reverse, status,
        {config with source := state.source, expected := if config.expected == 0 then count else config.expected})

def readerRead (config : RecordReader) : RecordResult := readerReadRecord config

def readerFieldPos (positions : List FieldPosition) (index : Int) : Option FieldPosition :=
  if index < 0 then none else positions[index.toNat]?

private def readAll (config : RecordReader) (records : List Fields) : Nat → List Fields × String
  | 0 => ([], "fuel")
  | fuel + 1 =>
    let (fields, _, err, next) := readerReadRecord config
    if err == "EOF" then (records.reverse, "ok")
    else if err != "ok" then ([], err)
    else readAll next (fields :: records) fuel

def readerReadAll (config : RecordReader) : List Fields × String :=
  readAll config [] (config.source.input.length + 1)

theorem readerFieldPos_negative (positions : List FieldPosition) (i : Int) (negative : i < 0) :
    readerFieldPos positions i = none := by simp [readerFieldPos, negative]

theorem readerReadRecord_invalid (config : RecordReader) (bad : validDelim config.comma = false) :
    readerReadRecord config = ([], [], "delimiter", config) := by simp [readerReadRecord, bad]

theorem readerRead_invalid (config : RecordReader) (bad : validDelim config.comma = false) :
    readerRead config = ([], [], "delimiter", config) := by
  simp [readerRead, readerReadRecord, bad]

theorem readerReadAll_invalid (config : RecordReader) (bad : validDelim config.comma = false) :
    readerReadAll config = ([], "delimiter") := by
  simp [readerReadAll, readAll, readerReadRecord, bad]

end GoLean.Encoding.Csv
