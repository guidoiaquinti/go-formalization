import Init.Omega

namespace GoLean.Runtime.PrintHexOptions

private def hexDigit (digit : Nat) : Char :=
  Char.ofNat (if digit < 10 then 48 + digit else 87 + digit)

private def digits (value : Nat) (fuel : Nat) : List Char :=
  let digit := hexDigit (value % 16)
  match fuel with
  | 0 => [digit]
  | fuel + 1 => if value < 16 then [digit] else digits (value / 16) fuel ++ [digit]

private def paddedDigits (minDigits : Int) (value : Nat) : List Char :=
  let raw := digits value 15
  List.replicate (minDigits.toNat - raw.length) '0' ++ raw

/-- Visible output of runtime.printhexopts with enough capacity and minimum
width at most 98, so the fixed stack buffer can also fit an optional prefix. -/
def printhexopts (include0x : Bool) (minDigits : Int) (value : Nat) : List Char :=
  if include0x then '0' :: 'x' :: paddedDigits minDigits value else paddedDigits minDigits value

theorem printhexopts_prefix (minDigits : Int) (value : Nat) :
    printhexopts true minDigits value = '0' :: 'x' :: printhexopts false minDigits value := rfl

theorem printhexopts_width (minDigits : Int) (value : Nat) :
    (printhexopts false minDigits value).length =
      max minDigits.toNat (printhexopts false 0 value).length := by
  simp [printhexopts, paddedDigits]
  omega

theorem printhexopts_single (value : Nat) (single : value < 16) :
    printhexopts false 0 value = [Char.ofNat (if value < 10 then 48 + value else 87 + value)] := by
  simp [printhexopts, paddedDigits, digits, hexDigit, single, Nat.mod_eq_of_lt single]

theorem printhexopts_maximum :
    String.ofList (printhexopts true 17 18446744073709551615) = "0x0ffffffffffffffff" := by
  decide

end GoLean.Runtime.PrintHexOptions
