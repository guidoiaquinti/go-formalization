import GoLean.Text.Tabwriter.WriteLines

namespace GoLean.Text.Tabwriter

structure FormatCell extends LineCell where
  hardTab : Bool

structure FormatConfig where
  output : LineConfig
  minimum : Nat
  padding : Nat
  discardEmpty : Bool

private def hasColumn (column : Nat) (line : List FormatCell) : Bool :=
  column + 1 < line.length

private def formatColumns (config : FormatConfig) (buffer : List Nat)
    (lines : List (List FormatCell)) (current : Nat) :
    Nat → List Nat → Nat → Nat → Nat → Nat × List (List Nat)
  | 0, widths, pos, first, last =>
    writeLines { config.output with widths } buffer (lines.map (·.map FormatCell.toLineCell))
      current pos first last
  | fuel + 1, widths, pos, first, last =>
    let column := widths.length
    let write := writeLines { config.output with widths } buffer
      (lines.map (·.map FormatCell.toLineCell)) current
    let rec blocks (remaining start cursor : Nat) : Nat × List (List Nat) :=
      match remaining with
      | 0 => write cursor start last
      | n + 1 =>
        let candidates := (lines.drop start).take (last - start)
        let gap := (candidates.takeWhile (fun line => !hasColumn column line)).length
        let firstBlock := start + gap
        if firstBlock ≥ last then write cursor start last
        else
          let (afterGap, before) := write cursor start firstBlock
          let block := (candidates.drop gap).takeWhile (hasColumn column)
          let cells := block.filterMap (·[column]?)
          let discard := config.discardEmpty && cells.all (fun c => c.width == 0 && !c.hardTab)
          let width := if discard then 0 else
            cells.foldl (fun w c => max w (c.width + config.padding)) config.minimum
          let blockEnd := firstBlock + block.length
          let (afterBlock, inside) := formatColumns config buffer lines current fuel
            (widths ++ [width]) afterGap firstBlock blockEnd
          let (afterRest, rest) := blocks n blockEnd afterBlock
          (afterRest, before ++ inside ++ rest)
    blocks (last - first) first pos

/-- Go 1.27.0, src/text/tabwriter/tabwriter.go:351–407.
The widest line bounds recursive column depth. -/
def format (config : FormatConfig) (buffer : List Nat) (lines : List (List FormatCell))
    (current pos first last : Nat) : Nat × List (List Nat) :=
  formatColumns config buffer lines current
    (lines.foldl (fun n line => max n line.length) 0) config.output.widths pos first last

theorem format_emptyRange (config : FormatConfig) (buffer : List Nat)
    (lines : List (List FormatCell)) (current pos line : Nat) :
    format config buffer lines current pos line line = (pos, []) := by
  unfold format
  cases (lines.foldl (fun n line => max n line.length) 0) <;>
    simp [formatColumns, formatColumns.blocks, writeLines_emptyRange]

end GoLean.Text.Tabwriter
