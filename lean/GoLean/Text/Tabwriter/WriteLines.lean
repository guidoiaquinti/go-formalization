import GoLean.Text.Tabwriter.Output

namespace GoLean.Text.Tabwriter

structure LineConfig where
  alignRight : Bool
  tabIndent : Bool
  debug : Bool
  pad : Nat
  tabWidth : Nat
  widths : List Nat

structure LineCell where
  size : Nat
  width : Nat

private def writeCells (config : LineConfig) (buffer : List Nat) :
    Nat → Nat → Bool → List LineCell → Nat × List (List Nat)
  | _, pos, _, [] => (pos, [])
  | column, pos, useTabs, cell :: cells =>
    let separator := if column > 0 && config.debug then [[124]] else []
    let empty := cell.size == 0
    let padding := match config.widths[column]? with
      | none => []
      | some width =>
        (writePadding config.pad config.tabWidth cell.width width (empty && useTabs) 0 0).2
    let content := if empty then [] else [(buffer.drop pos).take cell.size]
    let output := if config.alignRight then padding ++ content else content ++ padding
    let (endPos, rest) := writeCells config buffer (column + 1) (pos + cell.size) (empty && useTabs) cells
    (endPos, separator ++ output ++ rest)

private def writeSelected (config : LineConfig) (buffer : List Nat) (lineCount currentSize : Nat) :
    Nat → Nat → List (List LineCell) → Nat × List (List Nat)
  | _, pos, [] => (pos, [])
  | index, pos, line :: lines =>
    let (afterCells, cells) := writeCells config buffer 0 pos config.tabIndent line
    let last := index + 1 == lineCount
    let suffix := if last then (buffer.drop afterCells).take currentSize else [10]
    let afterLine := afterCells + if last then currentSize else 0
    let (endPos, rest) := writeSelected config buffer lineCount currentSize (index + 1) afterLine lines
    (endPos, cells ++ [suffix] ++ rest)

/-- Go 1.27.0, src/text/tabwriter/tabwriter.go:296–346.
Offsets and cell widths describe valid buffered slices and nonnegative padding. -/
def writeLines (config : LineConfig) (buffer : List Nat) (lines : List (List LineCell))
    (currentSize pos line0 line1 : Nat) : Nat × List (List Nat) :=
  writeSelected config buffer lines.length currentSize line0 pos
    ((lines.drop line0).take (line1 - line0))

theorem writeLines_emptyRange (config : LineConfig) (buffer : List Nat)
    (lines : List (List LineCell)) (currentSize pos line : Nat) :
    writeLines config buffer lines currentSize pos line line = (pos, []) := by
  simp [writeLines, writeSelected]

theorem writeLines_lastEmpty (config : LineConfig) (buffer : List Nat) (size pos : Nat) :
    writeLines config buffer [[]] size pos 0 1 = (pos + size, [(buffer.drop pos).take size]) := rfl

end GoLean.Text.Tabwriter
