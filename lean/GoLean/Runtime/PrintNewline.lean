import GoLean.Runtime.PrintString

namespace GoLean.Runtime.PrintNewline

/-- Goroutine-local buffer contents after runtime.printnl. -/
def printnl (existing : List (BitVec 8)) (spare : Nat) : List (BitVec 8) :=
  existing ++ (GoLean.Runtime.PrintString.printstring [10]).take spare

theorem printnl_full (existing : List (BitVec 8)) : printnl existing 0 = existing := by
  simp [printnl, GoLean.Runtime.PrintString.printstring]

theorem printnl_fits (existing : List (BitVec 8)) (spare : Nat) :
    printnl existing (spare + 1) = existing ++ [10] := by
  simp [printnl, GoLean.Runtime.PrintString.printstring]

end GoLean.Runtime.PrintNewline
