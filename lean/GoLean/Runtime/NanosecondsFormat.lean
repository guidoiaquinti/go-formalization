import GoLean.Runtime.ErrorFormat
import Init.Omega

namespace GoLean.Runtime.NanosecondsFormat

open GoLean.Runtime.ErrorFormat (itoa)

private def digits (value : Nat) : String := (itoa 20 value).2

def decimal (value places : Nat) : String :=
  if places == 0 then digits value
  else
    let scale := 10 ^ places
    digits (value / scale) ++ "." ++ ((digits (value % scale + scale)).drop 1).toString

private def fitted (size value places : Nat) : Nat × String :=
  let rendered := decimal value places
  (size - rendered.length, rendered)

/-- Go 1.27.0 runtime/mgc.go:2214–2251. Select the decimal precision
from truncated microseconds, then format into the caller's buffer suffix.
Submicrosecond values instead occupy the first byte. -/
def fmtNSAsMS (size ns : Nat) : Nat × String :=
  if ns ≥ 10000000 then fitted size (ns / 1000000) 0
  else
    let micros := ns / 1000
    if micros == 0 then (0, "0")
    else if micros ≥ 1000 then fitted size (micros / 100) 1
    else if micros ≥ 100 then fitted size (micros / 10) 2
    else fitted size micros 3

theorem fmtNSAsMS_zero (size ns : Nat) (small : ns < 1000) :
    fmtNSAsMS size ns = (0, "0") := by
  have microZero : ns / 1000 = 0 := by omega
  simp [fmtNSAsMS, microZero, show ¬ ns ≥ 10000000 from by omega]

theorem fmtNSAsMS_whole (size ns : Nat) (large : ns ≥ 10000000) :
    fmtNSAsMS size ns = (size - (digits (ns / 1000000)).length, digits (ns / 1000000)) := by
  simp [fmtNSAsMS, fitted, decimal, large]

theorem fmtNSAsMS_fraction (size ns : Nat) (positive : ns ≥ 1000) (bounded : ns < 10000000) :
    let micros := ns / 1000
    let rendered := if micros < 100 then decimal micros 3
      else if micros < 1000 then decimal (micros / 10) 2
      else decimal (micros / 100) 1
    fmtNSAsMS size ns = (size - rendered.length, rendered) := by
  have nonzero : ns / 1000 ≠ 0 := by omega
  have below := Nat.not_le.mpr bounded
  by_cases first : ns / 1000 < 100
  · have belowFirst : ¬ ns / 1000 ≥ 100 := by omega
    have belowSecond : ¬ ns / 1000 ≥ 1000 := by omega
    simp [fmtNSAsMS, fitted, below, nonzero, first, belowFirst, belowSecond]
  · by_cases second : ns / 1000 < 1000
    · have aboveFirst : ns / 1000 ≥ 100 := by omega
      have belowSecond : ¬ ns / 1000 ≥ 1000 := by omega
      simp [fmtNSAsMS, fitted, below, nonzero, first, second, aboveFirst, belowSecond]
    · have aboveSecond : ns / 1000 ≥ 1000 := by omega
      simp [fmtNSAsMS, fitted, below, nonzero, first, second, aboveSecond]

end GoLean.Runtime.NanosecondsFormat
