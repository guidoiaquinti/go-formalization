import GoLean.Encoding.Xml.DecoderPosition

open GoLean.Encoding.Xml

private def field (s : String) : IO Int :=
  match s.toInt? with
  | some value => pure value
  | none => throw (IO.userError s!"invalid position field: {s}")

private def display {α : Type} (value : Option α) (render : α → String) : String :=
  value.map render |>.getD "panic"

private def run (w : Nat) (present : Bool) (offset lineStart line nextByte length consumed : Int) :
    String :=
  let state : Option (PositionState w) := if present then
      some ⟨BitVec.ofInt 64 offset, BitVec.ofInt 64 lineStart, BitVec.ofInt w line,
        BitVec.ofInt w nextByte, if length < 0 then none else some ⟨length.toNat, consumed.toNat⟩⟩
    else none
  let outOffset := display (decoderInputOffset state) (fun n => toString n.toInt)
  let outPosition := display (decoderInputPos state) (fun (l, c) => s!"{l.toInt},{c.toInt}")
  let outSaved := display (decoderSavedOffset state) (fun n => toString n.toInt)
  s!"{outOffset} {outPosition} {outSaved}"

def main : IO Unit := do
  let stdin ← IO.getStdin
  let stdout ← IO.getStdout
  repeat
    let row ← stdin.getLine
    if row.isEmpty then break
    let [width, present, offset, lineStart, line, nextByte, length, consumed] :=
      row.trimAscii.toString.splitOn " "
      | throw (IO.userError "invalid XML decoder position row")
    stdout.putStrLn (run (← field width).toNat (present == "1") (← field offset)
      (← field lineStart) (← field line) (← field nextByte) (← field length) (← field consumed))
