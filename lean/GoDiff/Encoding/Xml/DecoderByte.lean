import GoLean.Encoding.Xml.DecoderByte

open GoLean.Encoding.Xml

private def parseInt (s : String) : IO Int :=
  match s.toInt? with
  | some value => pure value
  | none => throw (IO.userError s!"not an integer: {s}")

private def parseBytes (s : String) : IO (Option (List UInt8)) :=
  if s == "nil" then pure none else
    some <$> (s.splitOn ",").tail.mapM (fun item => do pure (UInt8.ofNat (← parseInt item).toNat))

private def displayBytes (data : Option (List UInt8)) : String :=
  match data with
  | none => "nil"
  | some bytes => "some" ++ String.join (bytes.map (fun b => "," ++ toString b.toNat))

private def displayError (e : Option DecoderReadError) : String :=
  match e with
  | none => "clear"
  | some .eof => "eof"
  | some (.prior n) => toString n

private def displayState {w : Nat} (s : DecoderByteState w) : String :=
  String.intercalate " " [toString s.offset.toInt, toString s.lineStart.toInt, toString s.line.toInt,
    toString s.nextByte.toInt, displayBytes s.reader, toString s.reads, displayBytes s.saved,
    displayError s.err]

private def run (w : Nat) (present : Bool) (offset lineStart line nextByte : Int)
    (reader saved : Option (List UInt8)) (error : Option DecoderReadError) (b : UInt8) : String :=
  let state : Option (DecoderByteState w) := if present then
      some ⟨BitVec.ofInt 64 offset, BitVec.ofInt 64 lineStart, BitVec.ofInt w line,
        BitVec.ofInt w nextByte, reader, 0, saved, error⟩
    else none
  let got := match decoderGetc state with
    | none => "panic"
    | some (c, ok, d) => s!"{c.toNat} {if ok then 1 else 0} " ++ displayState d
  let unread := match decoderUngetc state b with
    | none => "panic"
    | some d => displayState d
  got ++ "|" ++ unread

def main : IO Unit := do
  let stdin ← IO.getStdin
  let stdout ← IO.getStdout
  repeat
    let row ← stdin.getLine
    if row.isEmpty then break
    let [width, present, offset, lineStart, line, nextByte, reader, saved, error, byte] :=
      row.trimAscii.toString.splitOn " "
      | throw (IO.userError "invalid XML byte-state row")
    let err ← match error with
      | "clear" => pure none
      | "eof" => pure (some .eof)
      | value => pure (some (.prior (← parseInt value).toNat))
    stdout.putStrLn (run (← parseInt width).toNat (present == "1") (← parseInt offset)
      (← parseInt lineStart) (← parseInt line) (← parseInt nextByte)
      (← parseBytes reader) (← parseBytes saved) err (UInt8.ofNat (← parseInt byte).toNat))
