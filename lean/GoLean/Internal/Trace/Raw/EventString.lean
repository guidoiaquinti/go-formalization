import GoLean.Strconv.QuoteString

namespace GoLean.Internal.Trace.Raw

private def bytes (s : String) : List Nat := s.toUTF8.data.toList.map UInt8.toNat

private def field (name : String) (value : Nat) : String :=
  name ++ "=" ++ toString value

/-- Go 1.27.0, src/internal/trace/raw/event.go:32–60 and textreader.go:139.
The caller supplies the version's resolved event specification. -/
def eventString (name : String) (names : List String) (stack : Bool) (args : List Nat)
    (data : Option (List Nat)) : List Nat :=
  let fixed := (names.zip args).map fun (key, value) => " " ++ field key value
  let frames := if stack then
    ((args.drop names.length).zipIdx).map fun (value, index) =>
      (if index % 4 == 0 then "\n\t" else " ") ++
        field (["pc", "func", "file", "line"][index % 4]?.getD "") value
    else []
  bytes (name ++ String.join fixed ++ String.join frames) ++
    match data with
    | none => []
    | some payload => bytes "\n\tdata=" ++ GoLean.Strconv.QuoteString.quote payload

theorem eventString_dataSuffix (name : String) (names : List String) (stack : Bool)
    (args payload : List Nat) :
    eventString name names stack args (some payload) =
      eventString name names stack args none ++ bytes "\n\tdata=" ++
        GoLean.Strconv.QuoteString.quote payload := by
  simp [eventString, List.append_assoc]

/-- Go 1.27.0, src/internal/trace/raw/textwriter.go:30–40.
Codes are success (0), write error (1), and version mismatch (2). -/
def textWriterWriteEvent (sameVersion failed : Bool) (name : String) (names : List String)
    (stack : Bool) (args : List Nat) (data : Option (List Nat)) : Nat × Option (List Nat) :=
  if sameVersion then (if failed then 1 else 0, some (eventString name names stack args data ++ [10]))
  else (2, none)

theorem textWriterWriteEvent_mismatch (failed : Bool) (name : String) (names : List String)
    (stack : Bool) (args : List Nat) (data : Option (List Nat)) :
    textWriterWriteEvent false failed name names stack args data = (2, none) := rfl

theorem textWriterWriteEvent_line (failed : Bool) (name : String) (names : List String)
    (stack : Bool) (args : List Nat) (data : Option (List Nat)) :
    (textWriterWriteEvent true failed name names stack args data).2 =
      some (eventString name names stack args data ++ [10]) := rfl

end GoLean.Internal.Trace.Raw
