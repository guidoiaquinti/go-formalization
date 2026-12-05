namespace GoLean.Go.Token

structure LineTable where
  offsets : List Int
  capacity : Nat

/-- These observations are taken while the mutex is held.
Go 1.27.0 src/go/token/position.go:141–147 and 183–189. -/
def fileLineCount (lines : Option LineTable) : Nat :=
  lines.map (fun table => table.offsets.length) |>.getD 0

def fileLines (lines : Option LineTable) : Option LineTable := lines

theorem fileLineCount_length (lines : LineTable) :
    fileLineCount (some lines) = lines.offsets.length := rfl

theorem fileLines_stored (lines : Option LineTable) : fileLines lines = lines := rfl

end GoLean.Go.Token
