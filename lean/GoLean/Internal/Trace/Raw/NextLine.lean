import GoLean.Internal.Trace.Raw.ReadToken

namespace GoLean.Internal.Trace.Raw

inductive LineResult where
  | line (text : List Nat)
  | eof
  | scannerError

/-- Go 1.27.0, src/internal/trace/raw/textreader.go:122–137.
Input lines are the scanner's emitted texts and the flag records its terminal error. -/
def nextLine (failed : Bool) : List (List Nat) → LineResult × List (List Nat)
  | [] => (if failed then .scannerError else .eof, [])
  | text :: rest =>
    if (readToken text).1.isEmpty then nextLine failed rest else (.line text, rest)

theorem nextLine_skip (failed : Bool) (text : List Nat) (rest : List (List Nat))
    (empty : (readToken text).1.isEmpty = true) :
    nextLine failed (text :: rest) = nextLine failed rest := by
  simp [nextLine, empty]

theorem nextLine_keep (failed : Bool) (text : List Nat) (rest : List (List Nat))
    (nonempty : (readToken text).1.isEmpty = false) :
    nextLine failed (text :: rest) = (.line text, rest) := by
  simp [nextLine, nonempty]

end GoLean.Internal.Trace.Raw
