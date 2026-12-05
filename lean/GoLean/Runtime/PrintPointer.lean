import GoLean.Runtime.PrintHex
import Init.Omega

namespace GoLean.Runtime.PrintPointer

open GoLean.Runtime.PrintHex (printhex)
open GoLean.Runtime.PrintHexOptions (printhexopts)

/-- Pinned Go 1.27.0, runtime/print.go:257–259. The input is the
unsigned native pointer carrier after conversion to uintptr. -/
def printpointer (minDigits : Int) (address : BitVec width) : List Char :=
  printhex minDigits address.toNat

theorem printpointer_prefix (minDigits : Int) (address : BitVec width) :
    printpointer minDigits address =
      '0' :: 'x' :: printhexopts false minDigits address.toNat :=
  GoLean.Runtime.PrintHex.printhex_prefix minDigits address.toNat

theorem printpointer_width (minDigits : Int) (address : BitVec width) :
    (printpointer minDigits address).length =
      2 + max minDigits.toNat (printhexopts false 0 address.toNat).length := by
  rw [printpointer_prefix, List.length_cons, List.length_cons,
    GoLean.Runtime.PrintHexOptions.printhexopts_width]
  omega

end GoLean.Runtime.PrintPointer
