import Init.Data.BitVec.Basic

namespace GoLean.Runtime.PrintIndented

/-- Observable output of runtime.printindented on the normal printing path.
The source writes a tab after every newline, even a final newline. -/
def printindented : List (BitVec 8) → List (BitVec 8)
  | [] => []
  | first :: rest =>
    first :: (if first = 10#8 then 9#8 :: printindented rest else printindented rest)

theorem printindented_empty : printindented [] = [] := rfl

theorem printindented_newline (rest : List (BitVec 8)) :
    printindented (10#8 :: rest) = 10#8 :: 9#8 :: printindented rest := rfl

theorem printindented_other (first : BitVec 8) (rest : List (BitVec 8)) (ordinary : first ≠ 10#8) :
    printindented (first :: rest) = first :: printindented rest := by
  simp [printindented, ordinary]

theorem printindented_append (first second : List (BitVec 8)) :
    printindented (first ++ second) = printindented first ++ printindented second := by
  induction first with
  | nil => rfl
  | cons first rest ih =>
    by_cases newline : first = 10#8 <;> simp [printindented, newline, ih]

end GoLean.Runtime.PrintIndented
