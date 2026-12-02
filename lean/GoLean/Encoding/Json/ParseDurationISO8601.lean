import GoLean.Encoding.Json.TimeLexical
import GoLean.Encoding.Json.Wire.ParseCompare
import GoLean.Internal.Strconv.FloatRead

namespace GoLean.Encoding.Json

private def cutEither (input : List Nat) (a b : Nat) : List Nat × Option (List Nat) :=
  let before := input.takeWhile (fun c => c != a && c != b)
  (before, (input.drop before.length).tail?)

private structure DurationParts where
  nanos : Nat := 0
  invalid : Bool := false
  overflow : Bool := false
  inaccurate : Bool := false
  sawFraction : Bool := false

private def readDurationUnit (input : List Nat) (state : DurationParts)
    (designator unit : Nat) : List Nat × DurationParts :=
  let (number, suffix) := cutEither input designator (designator + 32)
  match suffix with
  | none => (input, state)
  | some rest =>
    if state.sawFraction then (input, state)
    else
      let (whole, fraction) := cutEither number 46 44
      let nominal := unit > 3600000000000
      let (fracNanos, fracOK) := match fraction with
        | none => (0, true)
        | some frac =>
          if frac.isEmpty || nominal then (0, false)
          else if unit == 1000000000 then TimeLexical.parsePaddedBase10 frac 9
          else
            let (bits, status) := GoLean.Internal.Strconv.FloatRead.parseFloat (48 :: 46 :: frac) 64
            let rounded := ((Float.ofBits bits.toUInt64) * unit.toUInt64.toFloat).round.toUInt64
            (rounded.toNat, status == .ok && (frac.drop 1).all (fun b => 48 ≤ b && b ≤ 57))
      let trimmed := whole.dropWhile (· == 48)
      let whole := if whole.isEmpty || !trimmed.isEmpty then trimmed else [48]
      let (magnitude, ok) := Wire.parseUint whole
      let sum := state.nanos + fracNanos + magnitude * unit
      (rest, {
        nanos := sum % 2^64
        overflow := state.overflow || (!ok && magnitude == 2^64-1) || sum ≥ 2^64
        invalid := state.invalid || !fracOK || (!ok && magnitude != 2^64-1)
        inaccurate := state.inaccurate || nominal
        sawFraction := fraction.isSome
      })

private def readDurationParts (input : List Nat) (state : DurationParts)
    (units : List (Nat × Nat)) : DurationParts :=
  let (rest, state) := units.foldl (fun (rest, state) (designator, unit) =>
    readDurationUnit rest state designator unit) (input, state)
  {state with invalid := state.invalid || !rest.isEmpty}

/-- Go 1.27.0 arshal_time.go:538–619. Date units have nominal lengths.
Minute and hour fractions use the Go float parser model and binary64 arithmetic. -/
def parseDurationISO8601 (input : List Nat) : Int × String :=
  let (unsigned, negative) := TimeLexical.consumeSign input true
  let (before, suffix) := cutEither unsigned 80 112
  let (date, time) := cutEither (suffix.getD []) 84 116
  let timeBytes := time.getD []
  let invalid := !before.isEmpty || suffix.isNone || time == some [] ||
    (date.isEmpty && timeBytes.isEmpty)
  let state := readDurationParts date {invalid := invalid}
    [(89, 31556952000000000), (77, 2629746000000000), (87, 604800000000000), (68, 86400000000000)]
  let state := readDurationParts timeBytes state
    [(72, 3600000000000), (77, 60000000000), (83, 1000000000)]
  let duration := TimeLexical.mayApplyDurationSign state.nanos negative
  if state.invalid then (0, "syntax")
  else if state.overflow || (negative != decide (duration < 0) && duration != 0) then (0, "range")
  else if state.inaccurate then (duration, "inaccurate")
  else (duration, "ok")

theorem parseDurationISO8601_nominal :
    parseDurationISO8601 [80,49,89,49,77,49,87,49,68,84,50,72] =
      (34885098000000000, "inaccurate") := by decide

theorem parseDurationISO8601_negativeLimit :
    parseDurationISO8601 [45,80,84,57,50,50,51,51,55,50,48,51,54,46,56,53,52,55,55,53,56,48,56,83] =
      (-9223372036854775808, "ok") := by decide

end GoLean.Encoding.Json
