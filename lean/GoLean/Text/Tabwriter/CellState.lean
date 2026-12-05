namespace GoLean.Text.Tabwriter

structure Cell where
  size : Int
  width : Int
  htab : Bool
  deriving DecidableEq

/-- Go 1.27.0, src/text/tabwriter/tabwriter.go:410–413. -/
def appendCell (bits : Nat) (buffer text : List Nat) (cell : Cell) : List Nat × Cell :=
  (buffer ++ text, { cell with size := (BitVec.ofInt bits (cell.size + text.length)).toInt })

theorem appendCell_buffer (bits : Nat) (buffer text : List Nat) (cell : Cell) :
    (appendCell bits buffer text cell).1 = buffer ++ text := rfl

theorem appendCell_size (bits : Nat) (buffer text : List Nat) (cell : Cell) :
    (appendCell bits buffer text cell).2 =
      ⟨(BitVec.ofInt bits (cell.size + text.length)).toInt, cell.width, cell.htab⟩ := rfl

/-- Go 1.27.0, src/text/tabwriter/tabwriter.go:462–468.
The optional line length represents the slice-bounds panic if no line exists. -/
def terminateCell (lines : List (List Cell)) (cell : Cell) (hard : Bool) :
    Option Nat × List (List Cell) × Cell :=
  let saved := { cell with htab := hard }
  match lines.reverse with
  | [] => (none, lines, saved)
  | last :: earlier =>
    (some (last.length + 1), earlier.reverse ++ [last ++ [saved]], ⟨0, 0, false⟩)

theorem terminateCell_noLine (cell : Cell) (hard : Bool) :
    terminateCell [] cell hard = (none, [], { cell with htab := hard }) := rfl

theorem terminateCell_adds (earlier : List (List Cell)) (last : List Cell) (cell : Cell) (hard : Bool) :
    terminateCell (earlier ++ [last]) cell hard =
      (some (last.length + 1), earlier ++ [last ++ [{ cell with htab := hard }]], ⟨0, 0, false⟩) := by
  simp [terminateCell]

end GoLean.Text.Tabwriter
