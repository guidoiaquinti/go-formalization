namespace GoLean.Go.Token

private def scanLineStarts : List Nat → Nat → Bool → List Nat
  | [], _, _ => []
  | byte :: rest, offset, start =>
    let next := scanLineStarts rest (offset + 1) (byte == 10)
    if start then offset :: next else next

/-- Go 1.27.0 src/go/token/position.go:214–233. LF marks
the next byte as a line start, if that byte exists. -/
def fileSetLinesForContent (content : List Nat) : Option (List Nat) :=
  if content.isEmpty then none else some (scanLineStarts content 0 true)

theorem fileSetLinesForContent_empty : fileSetLinesForContent [] = none := rfl
theorem fileSetLinesForContent_trailingLF : fileSetLinesForContent [10] = some [0] := rfl

/-- Go 1.27.0 src/go/token/position.go:159–179. None denotes a nil
line table; the outcome tag distinguishes the two panic bounds. -/
def fileMergeLine (lines : Option (List Int)) (line : Int) : String × Option (List Int) :=
  let old := lines.getD []
  if line < 1 then ("low", lines)
  else if old.length ≤ line then ("high", lines)
  else ("ok", some (old.take line.toNat ++ old.drop (line.toNat + 1)))

theorem fileMergeLine_zero (lines : Option (List Int)) :
    fileMergeLine lines 0 = ("low", lines) := rfl

theorem fileMergeLine_first :
    fileMergeLine (some [0, 3, 5]) 1 = ("ok", some [0, 5]) := rfl

theorem fileSetLinesForContent_internalLF :
    fileSetLinesForContent [255, 13, 10, 10, 128, 10] = some [0, 3, 4] := rfl

theorem fileMergeLine_high :
    fileMergeLine (some [0, 4, 8]) 3 = ("high", some [0, 4, 8]) := rfl

end GoLean.Go.Token
