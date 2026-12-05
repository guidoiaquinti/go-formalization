namespace GoLean.Go.Token

structure LineInfo where
  offset : Int
  filename : Int
  line : Int
  column : Int

/-- Go 1.27.0 src/go/token/position.go:268–281. The filename tag
stands for an unmodified stored string. -/
def fileAddLineColumnInfo (size : Int) (infos : List LineInfo) (entry : LineInfo) :
    List LineInfo :=
  if infos.getLast?.all (fun old => old.offset < entry.offset) && entry.offset < size then
    infos ++ [entry]
  else infos

/-- Go 1.27.0 src/go/token/position.go:260–264. -/
def fileAddLineInfo (size : Int) (infos : List LineInfo) (offset filename line : Int) :
    List LineInfo :=
  fileAddLineColumnInfo size infos ⟨offset, filename, line, 1⟩

theorem fileAddLineColumnInfo_rejectEnd (size : Int) (infos : List LineInfo)
    (entry : LineInfo) (outside : size ≤ entry.offset) :
    fileAddLineColumnInfo size infos entry = infos := by
  simp [fileAddLineColumnInfo, Int.not_lt.mpr outside]

theorem fileAddLineInfo_legacy (size : Int) (infos : List LineInfo) (offset filename line : Int) :
    fileAddLineInfo size infos offset filename line =
      fileAddLineColumnInfo size infos ⟨offset, filename, line, 1⟩ := rfl

theorem fileAddLineColumnInfo_accept (size : Int) (infos : List LineInfo) (entry : LineInfo)
    (ordered : infos.getLast?.all (fun old => old.offset < entry.offset) = true)
    (within : entry.offset < size) :
    fileAddLineColumnInfo size infos entry = infos ++ [entry] := by
  simp [fileAddLineColumnInfo, ordered, within]

theorem fileAddLineColumnInfo_rejectPrevious (size : Int) (infos : List LineInfo) (entry : LineInfo)
    (unordered : infos.getLast?.all (fun old => old.offset < entry.offset) = false) :
    fileAddLineColumnInfo size infos entry = infos := by
  simp [fileAddLineColumnInfo, unordered]

end GoLean.Go.Token
