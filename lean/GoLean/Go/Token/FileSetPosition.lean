import GoLean.Go.Token.FilePosition

namespace GoLean.Go.Token

structure FileInterval where
  filename : Int
  base : Int
  size : Int
  lines : List Int
  infos : List LineInfo

private def containsPos (file : FileInterval) (pos : Int) : Bool :=
  decide (file.base ≤ pos ∧ pos ≤ file.base + file.size)

/-- Go 1.27.0 src/go/token/position.go:557–584. Registered files do
not overlap, so a table lookup returns the same file as the tree. -/
def fileSetFile (files : List FileInterval) (cached : Option FileInterval) (pos : Int) :
    Option FileInterval :=
  if pos = 0 then none
  else match cached.filter (fun file => containsPos file pos) with
    | some file => some file
    | none => files.find? (fun file => containsPos file pos)

/-- Go 1.27.0 src/go/token/position.go:586–597. -/
def fileSetPositionFor (bits : Nat) (files : List FileInterval) (cached : Option FileInterval)
    (pos : Int) (adjusted : Bool) : ResolvedPosition :=
  match fileSetFile files cached pos with
  | none => ⟨0, 0, 0, 0⟩
  | some file =>
    filePositionFor bits file.base file.size file.filename pos file.lines file.infos adjusted

theorem fileSetFile_noPos (files : List FileInterval) (cached : Option FileInterval) :
    fileSetFile files cached 0 = none := rfl

theorem fileSetPositionFor_empty (bits : Nat) (pos : Int) (adjusted : Bool) :
    fileSetPositionFor bits [] none pos adjusted = ⟨0, 0, 0, 0⟩ := by
  by_cases zero : pos = 0 <;> simp [fileSetPositionFor, fileSetFile, zero]

/-- Go 1.27.0 src/go/token/position.go:599–603. -/
def fileSetPosition (bits : Nat) (files : List FileInterval) (cached : Option FileInterval)
    (pos : Int) : ResolvedPosition :=
  fileSetPositionFor bits files cached pos true

theorem fileSetPosition_adjusted (bits : Nat) (files : List FileInterval)
    (cached : Option FileInterval) (pos : Int) :
    fileSetPosition bits files cached pos = fileSetPositionFor bits files cached pos true := rfl

end GoLean.Go.Token
