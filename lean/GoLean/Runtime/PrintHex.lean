import GoLean.Runtime.PrintHexOptions

namespace GoLean.Runtime.PrintHex

open GoLean.Runtime.PrintHexOptions (printhexopts)

/-- Observable bytes of runtime.printhex, with the supplied minimum width
representing the setting read under the runtime print lock. -/
def printhex (minDigits : Int) (value : Nat) : List Char :=
  printhexopts true minDigits value

theorem printhex_prefix (minDigits : Int) (value : Nat) :
    printhex minDigits value = '0' :: 'x' :: printhexopts false minDigits value := by
  exact GoLean.Runtime.PrintHexOptions.printhexopts_prefix minDigits value

theorem printhex_width (minDigits : Int) (value : Nat) :
    (printhex minDigits value).length =
      2 + max minDigits.toNat (printhexopts false 0 value).length := by
  rw [printhex_prefix, List.length_cons, List.length_cons,
    GoLean.Runtime.PrintHexOptions.printhexopts_width]
  omega

end GoLean.Runtime.PrintHex
