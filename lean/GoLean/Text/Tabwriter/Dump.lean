namespace GoLean.Text.Tabwriter

private def bytes (s : String) : List Nat := s.toUTF8.data.toList.map UInt8.toNat

private def dumpCells : List Nat → List Nat → List Nat × List Nat
  | buffer, [] => ([], buffer)
  | buffer, size :: cells =>
    let (rendered, rest) := dumpCells (buffer.drop size) cells
    ([91] ++ buffer.take size ++ [93] ++ rendered, rest)

private def dumpLines : Nat → List Nat → List (List Nat) → List Nat
  | _, _, [] => [10]
  | index, buffer, line :: lines =>
    let (content, rest) := dumpCells buffer line
    bytes ("(" ++ toString index ++ ") ") ++ content ++ [10] ++ dumpLines (index + 1) rest lines

/-- Go 1.27.0, src/text/tabwriter/tabwriter.go:232–243.
Valid cell sizes describe consecutive slices of the buffered bytes. -/
def dump (buffer : List Nat) (lines : List (List Nat)) : List Nat :=
  dumpLines 0 buffer lines

theorem dump_noLines (buffer : List Nat) : dump buffer [] = [10] := rfl

theorem dump_singleCell (cell trailing : List Nat) :
    dump (cell ++ trailing) [[cell.length]] = bytes "(0) [" ++ cell ++ [93, 10, 10] := by
  simp [dump, dumpLines, dumpCells, bytes, List.append_assoc]
  rfl

end GoLean.Text.Tabwriter
