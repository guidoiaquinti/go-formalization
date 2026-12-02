import Init.Data.BitVec.Basic

namespace GoLean.Crypto.Des

private def schedule : List Nat := [1, 1, 2, 2, 2, 2, 2, 2, 1, 2, 2, 2, 2, 2, 2, 1]

private def rotateRound (last : BitVec 32) (shift : Nat) : BitVec 32 :=
  let left := (last <<< (4 + shift)) >>> 4
  let right := (last <<< 4) >>> (32 - shift)
  left ||| right

private def rotateRounds (last : BitVec 32) : List Nat → List (BitVec 32)
  | [] => []
  | shift :: shifts =>
    let next := rotateRound last shift
    next :: rotateRounds next shifts

/-- Go 1.27.0 crypto/des/block.go:203–214 and const.go:142.
Emits each intermediate key schedule rotation in round order. -/
def ksRotate (input : BitVec 32) : List (BitVec 32) :=
  rotateRounds input schedule

private theorem rotateRounds_length (last : BitVec 32) (shifts : List Nat) :
    (rotateRounds last shifts).length = shifts.length := by
  induction shifts generalizing last with
  | nil => rfl
  | cons shift shifts ih => simp [rotateRounds, ih]

theorem ksRotate_length (input : BitVec 32) : (ksRotate input).length = 16 := by
  simp [ksRotate, rotateRounds_length, schedule]

theorem ksRotate_wrap_and_discard :
    (ksRotate 0xf8000000).head? = some 1 ∧
    (ksRotate 0xf8000000).getLast? = some 0x08000000 := by decide

end GoLean.Crypto.Des
