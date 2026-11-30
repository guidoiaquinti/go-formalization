import Init.Data.BitVec.Lemmas

namespace GoLean.Runtime

/-- Go 1.27.0 src/runtime/stubs.go:390. Subtraction wraps at the uintptr width. -/
def alignDown (n a : BitVec width) : BitVec width :=
  n &&& ~~~(a - 1)

theorem alignDown_bit (n a : BitVec width) (i : Nat) (inRange : i < width) :
    (alignDown n a).getLsbD i = (n.getLsbD i && !(a - 1).getLsbD i) := by
  simp [alignDown, inRange]

end GoLean.Runtime
