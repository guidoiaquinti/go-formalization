namespace GoLean.Runtime.CallStack

/-- The non-inlined symbolic projection of a resolved stack frame.
Go 1.27.0 src/runtime/extern.go:306–342 and src/runtime/symtab.go:777–804. -/
structure Frame where
  name : String
  line : Nat

def caller (stack : List Frame) (skip : Nat) : Option Frame :=
  stack[skip + 1]?

def callers (stack : List Frame) (skip size : Nat) : List Frame :=
  (stack.drop skip).take size

/-- Lookup over the abstract valid in-function PCs in the tested domain. -/
def funcForPC (resolved : List (Nat × String)) (pc : Nat) : Option String :=
  (resolved.find? fun row => row.1 == pc).map Prod.snd

theorem caller_zero (boundary frame : Frame) (more : List Frame) :
    caller (boundary :: frame :: more) 0 = some frame := rfl

theorem callers_zero (stack : List Frame) (skip : Nat) :
    callers stack skip 0 = [] := by simp [callers]

theorem funcForPC_head (pc : Nat) (name : String) (more : List (Nat × String)) :
    funcForPC ((pc, name) :: more) pc = some name := by simp [funcForPC]

end GoLean.Runtime.CallStack
