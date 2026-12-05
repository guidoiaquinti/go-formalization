namespace GoLean.Text.Tabwriter

/-- Go 1.27.0, src/text/tabwriter/tabwriter.go:251–259.
Modes 1 and 2 represent a short and an excess count. Mode 3 represents
a destination error, which takes precedence over the count. -/
def write0 (mode : Nat) : Nat :=
  if mode = 3 then 2 else if mode = 1 ∨ mode = 2 then 1 else 0

def runWrites (mode failAt : Nat) (calls : List (List Nat)) : Nat × List (List Nat) :=
  if failAt = 0 ∨ calls.length < failAt then (0, calls)
  else
    let failure := write0 mode
    if failure = 0 then (0, calls) else (failure, calls.take failAt)

/-- Go 1.27.0, src/text/tabwriter/tabwriter.go:261–267.
The source is nonempty. A negative count is a slice-bounds panic. -/
def writeN (source : List Nat) (count : Int) (mode failAt : Nat) : Nat × List (List Nat) :=
  if count < 0 then (3, [])
  else
    let full := (count.toNat - 1) / source.length
    let last := count.toNat - full * source.length
    runWrites mode failAt (List.replicate full source ++ [source.take last])

/-- Go 1.27.0, src/text/tabwriter/tabwriter.go:274–292.
Widths are nonnegative and intermediate arithmetic fits a Go int. -/
def writePadding (pad tabWidth textWidth cellWidth : Nat) (useTabs : Bool)
    (mode failAt : Nat) : Nat × List (List Nat) :=
  if pad = 9 ∨ useTabs = true then
    if tabWidth = 0 then (0, [])
    else
      let aligned := (cellWidth + tabWidth - 1) / tabWidth * tabWidth
      if aligned < textWidth then (4, [])
      else writeN (List.replicate 8 9) ((aligned - textWidth + tabWidth - 1) / tabWidth) mode failAt
  else writeN (List.replicate 8 pad) (Int.ofNat cellWidth - Int.ofNat textWidth) mode failAt

theorem write0_destinationError : write0 3 = 2 := rfl
theorem write0_countMismatch : write0 1 = 1 ∧ write0 2 = 1 := by decide

theorem writeN_zero (source : List Nat) (mode failAt : Nat) :
    writeN source 0 mode failAt = runWrites mode failAt [[]] := by
  simp [writeN]

theorem writePadding_tabsZero (pad textWidth cellWidth mode failAt : Nat) :
    writePadding pad 0 textWidth cellWidth true mode failAt = (0, []) := by
  simp [writePadding]

end GoLean.Text.Tabwriter
