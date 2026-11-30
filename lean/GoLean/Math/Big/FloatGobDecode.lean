import GoLean.Math.Big.FloatValidate
import GoLean.Math.Big.FloatRound
import Init.Data.BitVec.Basic

namespace GoLean.Math.Big.FloatGobDecode

structure State where
  mode : Nat := 0
  accuracy : Int := 0
  form : Nat := 0
  negative : Bool := false
  precision : Nat := 0
  exponent : Int := 0
  mantissa : Nat := 0
  words : Nat := 0

private def be (bytes : List Nat) : Nat :=
  bytes.foldl (fun n byte => n * 256 + byte) 0

private def applyOldPrecision (width : Nat) (z : State) (oldPrecision oldMode : Nat) : State × Bool :=
  if oldPrecision == 0 then (z, false)
  else
    let old := z.precision
    let z := {z with mode := oldMode, precision := oldPrecision, accuracy := 0}
    let bits := z.words * width
    if z.form != 1 || oldPrecision >= old || bits <= oldPrecision then (z, false)
    else if oldMode >= 6 && z.mantissa % 2 ^ (bits - oldPrecision) != 0 then
      let words := (oldPrecision + width - 1) / width
      ({z with words, mantissa := z.mantissa / 2 ^ ((z.words - words) * width)}, true)
    else
      let rounded := FloatRound.round width
        ⟨z.form, z.negative, z.precision, z.mode, z.exponent, z.accuracy, z.mantissa, z.words⟩ false
      ({z with
        form := rounded.form
        exponent := rounded.exponent
        accuracy := rounded.accuracy
        mantissa := rounded.mantissa
        words := rounded.words}, false)

/-- Decode the header, optionally restore existing destination precision and mode,
    then validate. A short finite encoding returns before restoration. -/
def gobDecode (width : Nat) (z : State) (buf : List Nat) : State × String :=
  match buf with
  | [] => ({}, "")
  | version :: _ =>
    if buf.length < 6 then (z, "Float.GobDecode: buffer too small")
    else if version != 1 then (z, s!"Float.GobDecode: encoding version {version} not supported")
    else
      let oldPrecision := z.precision
      let oldMode := z.mode
      let b := buf[1]!
      let z := { z with
        mode := b / 32
        accuracy := Int.ofNat (b / 8 % 4) - 1
        form := b / 2 % 4
        negative := b % 2 != 0
        precision := be ((buf.drop 2).take 4) }
      if z.form == 1 && buf.length < 10 then
        (z, "Float.GobDecode: buffer too small for finite form float")
      else
        let z := if z.form != 1 then z else
          let mantissa := be (buf.drop 10)
          { z with
            exponent := (BitVec.ofNat 32 (be ((buf.drop 6).take 4))).toInt
            mantissa
            words := if mantissa == 0 then 0 else mantissa.log2 / width + 1 }
        let (z, panicked) := applyOldPrecision width z oldPrecision oldMode
        if panicked then (z, "panic:unreachable")
        else
          let diagnostic := FloatValidate.validate0 width z.form z.precision z.words z.mantissa z.negative z.exponent
          (z, if diagnostic.isEmpty then "" else "Float.GobDecode: " ++ diagnostic)

theorem gobDecode_empty (width : Nat) (z : State) :
    gobDecode width z [] = ({}, "") := rfl

theorem gobDecode_halfwayCarry :
    gobDecode 64 {precision := 2}
      [1, 2, 0, 0, 0, 100, 0, 0, 0, 1, 0xe0, 0, 0, 0, 0, 0, 0, 0] =
      ({accuracy := 1, form := 1, precision := 2, exponent := 2, mantissa := 2 ^ 63, words := 1}, "") := by
  rfl

end GoLean.Math.Big.FloatGobDecode
