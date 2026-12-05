import GoLean.Runtime.PrintHex
import Init.Omega

namespace GoLean.Runtime.PrintUintptr

open GoLean.Runtime.PrintHex (printhex)
open GoLean.Runtime.PrintHexOptions (printhexopts)

/-- Observable bytes of runtime.printuintptr. The input is the unsigned
mathematical value of the native word, with the supplied minimum width
representing the setting read under the runtime print lock. -/
def printuintptr (minDigits : Int) (value : Nat) : List Char :=
  printhex minDigits value

theorem printuintptr_prefix (minDigits : Int) (value : Nat) :
    printuintptr minDigits value = '0' :: 'x' :: printhexopts false minDigits value := by
  exact GoLean.Runtime.PrintHex.printhex_prefix minDigits value

theorem printuintptr_width (minDigits : Int) (value : Nat) :
    (printuintptr minDigits value).length =
      2 + max minDigits.toNat (printhexopts false 0 value).length := by
  rw [printuintptr_prefix, List.length_cons, List.length_cons,
    GoLean.Runtime.PrintHexOptions.printhexopts_width]
  omega

end GoLean.Runtime.PrintUintptr
