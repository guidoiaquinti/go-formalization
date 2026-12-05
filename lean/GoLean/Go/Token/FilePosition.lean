import GoLean.Go.Token.FilePosOffset
import GoLean.Go.Token.FileLineInfo

namespace GoLean.Go.Token

structure ResolvedPosition where
  filename : Int
  offset : Int
  line : Int
  column : Int

private def lastAt (offset : Int) (starts : List Int) : Option (Nat × Int) :=
  (starts.zipIdx.filter (fun (start, _) => start ≤ offset)).getLast?.map
    (fun (start, index) => (index + 1, start))

/-- Go 1.27.0 src/go/token/position.go:324–334. The first
matching or greater entry is the binary search's insertion point. -/
def searchLineInfos (infos : List LineInfo) (offset : Int) : Int :=
  let index := infos.findIdx (fun info => offset ≤ info.offset)
  match infos[index]? with
  | some info => if info.offset == offset then Int.ofNat index else Int.ofNat index - 1
  | none => Int.ofNat index - 1

theorem searchLineInfos_empty (offset : Int) : searchLineInfos [] offset = -1 := rfl

theorem searchLineInfos_firstDuplicate (offset : Int) :
    searchLineInfos [⟨offset, 1, 7, 0⟩, ⟨offset, 2, 9, 0⟩] offset = 0 := by
  simp [searchLineInfos, List.findIdx, List.findIdx.go]

/-- Go 1.27.0 src/go/token/position.go:336–372. The model assumes
sorted line and directive tables and no overflow in line/column arithmetic. -/
def fileUnpack (filename offset : Int) (starts : List Int) (infos : List LineInfo)
    (adjusted : Bool) : ResolvedPosition :=
  let (line, column) := ((lastAt offset starts).map (fun (i, start) =>
    (Int.ofNat i, offset - start + 1))).getD (0, 0)
  let original : ResolvedPosition := ⟨filename, offset, line, column⟩
  if !adjusted then original
  else
    let index := searchLineInfos infos offset
    match (if index < 0 then none else infos[index.toNat]?) with
      | none => original
      | some alt =>
        let renamed := {original with filename := alt.filename}
        match lastAt alt.offset starts with
        | none => renamed
        | some (originLine, _) =>
          let distance := line - Int.ofNat originLine
          let newColumn := if alt.column = 0 then 0
            else if distance = 0 then alt.column + (offset - alt.offset) else column
          {renamed with line := alt.line + distance, column := newColumn}

/-- Go 1.27.0 src/go/token/position.go:374–379. -/
def filePositionInternal (bits : Nat) (base size filename pos : Int)
    (starts : List Int) (infos : List LineInfo) (adjusted : Bool) : ResolvedPosition :=
  fileUnpack filename (fileOffset bits base size pos) starts infos adjusted

theorem fileUnpack_emptyLines (filename offset : Int) :
    fileUnpack filename offset [] [] false = ⟨filename, offset, 0, 0⟩ := rfl

/-- Go 1.27.0 src/go/token/position.go:380–391. -/
def filePositionFor (bits : Nat) (base size filename pos : Int)
    (starts : List Int) (infos : List LineInfo) (adjusted : Bool) : ResolvedPosition :=
  if pos = 0 then ⟨0, 0, 0, 0⟩
  else filePositionInternal bits base size filename pos starts infos adjusted

theorem filePositionInternal_emptyLines (bits : Nat) (base size filename pos : Int) :
    filePositionInternal bits base size filename pos [] [] false =
      ⟨filename, fileOffset bits base size pos, 0, 0⟩ := rfl

/-- Go 1.27.0 src/go/token/position.go:393–398. -/
def filePosition (bits : Nat) (base size filename pos : Int)
    (starts : List Int) (infos : List LineInfo) : ResolvedPosition :=
  filePositionFor bits base size filename pos starts infos true

theorem filePositionFor_noPos (bits : Nat) (base size filename : Int) (starts : List Int)
    (infos : List LineInfo) (adjusted : Bool) :
    filePositionFor bits base size filename 0 starts infos adjusted = ⟨0, 0, 0, 0⟩ := rfl

theorem filePosition_adjusted (bits : Nat) (base size filename pos : Int)
    (starts : List Int) (infos : List LineInfo) :
    filePosition bits base size filename pos starts infos =
      filePositionFor bits base size filename pos starts infos true := rfl

/-- Go 1.27.0 src/go/token/position.go:318–322. -/
def fileLine (bits : Nat) (base size filename pos : Int)
    (starts : List Int) (infos : List LineInfo) : Int :=
  (filePosition bits base size filename pos starts infos).line

theorem fileLine_noPos (bits : Nat) (base size filename : Int)
    (starts : List Int) (infos : List LineInfo) :
    fileLine bits base size filename 0 starts infos = 0 := rfl

theorem filePositionFor_directiveModes :
    filePositionFor 64 11 12 1 17 [0, 4, 8] [⟨1, 2, 50, 0⟩] true = ⟨2, 6, 51, 0⟩ ∧
    filePositionFor 64 11 12 1 17 [0, 4, 8] [⟨1, 2, 50, 0⟩] false = ⟨1, 6, 2, 3⟩ :=
  ⟨rfl, rfl⟩

theorem fileLine_adjusted (bits : Nat) (base size filename pos : Int)
    (starts : List Int) (infos : List LineInfo) :
    fileLine bits base size filename pos starts infos =
      (filePositionFor bits base size filename pos starts infos true).line := rfl

end GoLean.Go.Token
