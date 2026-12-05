import GoLean.Runtime.ErrorFormat

namespace GoLean.Runtime.PrintInt

open GoLean.Runtime.ErrorFormat (itoa)

/-- Observable bytes emitted by runtime.printint for an input in the signed 64-bit range. -/
def printint (value : Int) : String :=
  let negative := value < 0
  let digits := (itoa 20 value.natAbs).2
  if negative then "-" ++ digits else digits

theorem printint_nonnegative (magnitude : Nat) :
    printint (Int.ofNat magnitude) = (itoa 20 magnitude).2 := by
  simp [printint]

theorem printint_negative (magnitude : Nat) :
    printint (Int.negSucc magnitude) = "-" ++ (itoa 20 (magnitude + 1)).2 := by
  simp [printint]

theorem printint_minimum : printint (-9223372036854775808) = "-9223372036854775808" := by
  decide

end GoLean.Runtime.PrintInt
