import Init

namespace GoLean.Math.Big.DivRecursiveStep

structure Receipt where
  quotientStorage : Nat
  remainderStorage : Nat
deriving Repr, DecidableEq

private def wordLen (wordBits value : Nat) : Nat :=
  if value == 0 then 0 else (value.log2 + wordBits) / wordBits

def divRecursiveStep (wordBits threshold quotientWords dividend divisor destination : Nat) :
    Receipt :=
  let uLen := wordLen wordBits dividend
  let vLen := wordLen wordBits divisor
  if uLen == 0 then
    ⟨0, 0⟩
  else if uLen < vLen then
    ⟨destination, dividend⟩
  else
    let quotient := dividend / divisor
    let remainder := dividend % divisor
    let storageLimit := 2 ^ (wordBits * quotientWords)
    let result :=
      if vLen < threshold then
        let overwritten := min quotientWords (uLen - vLen + 1)
        let lowLimit := 2 ^ (wordBits * overwritten)
        destination / lowLimit * lowLimit + quotient
      else destination + quotient
    ⟨result % storageLimit, remainder⟩

theorem clearsZero (wordBits threshold quotientWords divisor destination : Nat) :
    divRecursiveStep wordBits threshold quotientWords 0 divisor destination = ⟨0, 0⟩ := rfl

theorem basicPreservesHighWord :
    divRecursiveStep 4 40 3 2500 150 1023 = ⟨784, 100⟩ := by decide

theorem recursiveAdds :
    divRecursiveStep 4 2 3 2500 150 1023 = ⟨1039, 100⟩ := by decide

end GoLean.Math.Big.DivRecursiveStep
