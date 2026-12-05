import GoLean.Runtime.PrintInt
import GoLean.Runtime.PrintPointer

namespace GoLean.Runtime.PrintSlice

open GoLean.Runtime.PrintInt (printint)
open GoLean.Runtime.PrintPointer (printpointer)
open GoLean.Runtime.PrintHexOptions (printhexopts)

/-- Pinned Go 1.27.0, runtime/print.go:268–272. The slice header
supplies length, capacity, and its unsigned native backing address. -/
def printslice (length capacity : Nat) (minDigits : Int) (address : BitVec width) : String :=
  "[" ++ printint (Int.ofNat length) ++ "/" ++ printint (Int.ofNat capacity) ++ "]" ++
    String.ofList (printpointer minDigits address)

theorem printslice_spec (length capacity : Nat) (minDigits : Int) (address : BitVec width) :
    printslice length capacity minDigits address =
      "[" ++ (GoLean.Runtime.ErrorFormat.itoa 20 length).2 ++ "/" ++ (GoLean.Runtime.ErrorFormat.itoa 20 capacity).2 ++ "]" ++
        String.ofList ('0' :: 'x' :: printhexopts false minDigits address.toNat) := by
  unfold printslice
  rw [GoLean.Runtime.PrintInt.printint_nonnegative length,
    GoLean.Runtime.PrintInt.printint_nonnegative capacity,
    GoLean.Runtime.PrintPointer.printpointer_prefix]

end GoLean.Runtime.PrintSlice
