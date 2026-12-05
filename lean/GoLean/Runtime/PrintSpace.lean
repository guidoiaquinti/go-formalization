import GoLean.Runtime.PrintString

namespace GoLean.Runtime.PrintSpace

/-- Goroutine-local buffer contents after runtime.printsp. -/
def printsp (existing : List (BitVec 8)) (spare : Nat) : List (BitVec 8) :=
  existing ++ (GoLean.Runtime.PrintString.printstring [32]).take spare

theorem printsp_full (existing : List (BitVec 8)) : printsp existing 0 = existing := by
  simp [printsp, GoLean.Runtime.PrintString.printstring]

theorem printsp_fits (existing : List (BitVec 8)) (spare : Nat) :
    printsp existing (spare + 1) = existing ++ [32] := by
  simp [printsp, GoLean.Runtime.PrintString.printstring]

end GoLean.Runtime.PrintSpace
