import GoLean.Math.Big.FloatState

namespace GoLean.Math.Big.FloatBinaryFormat

open FloatState (State set)

private def bitCount (n : Nat) : Nat := n.log2 + 1

private def atWidth (n width : Nat) : Nat :=
  n * 2^(width-bitCount n) / 2^(bitCount n-width)

private def exponent (e : Int) (minDigits : Nat) : String :=
  let digits := toString e.natAbs
  let zeros := String.ofList (List.replicate (minDigits - digits.length) '0')
  (if e < 0 then "-" else "+") ++ zeros ++ digits

private def hex (n : Nat) : List Char := Nat.toDigits 16 n

def fmtB (x : State) : String :=
  match x.magnitude with
  | .finite n e =>
    s!"{atWidth n x.precision}p{exponent (e + Int.ofNat (bitCount n) - Int.ofNat x.precision) 1}"
  | _ => "0"

def fmtP (x : State) : String :=
  match x.magnitude with
  | .finite n e =>
    let width := (bitCount n + 3) / 4 * 4
    let digits := ((hex (atWidth n width)).reverse.dropWhile (· == '0')).reverse
    s!"0x.{String.ofList digits}p{exponent (e + Int.ofNat (bitCount n)) 1}"
  | _ => "0"

def fmtX (x : State) (precision : Int) : String :=
  match x.magnitude with
  | .finite n _ =>
    let low := n &&& (2^bitCount n - n)
    let digits := if precision < 0 then (bitCount n - 1 - low.log2 + 3)/4 else precision.toNat
    let width := 1 + 4*digits
    let target := set { x with precision := width } x false
    match target.magnitude with
    | .finite q e =>
      let chars := (hex (atWidth q width)).drop 1
      let fraction := if chars.isEmpty then "" else "." ++ String.ofList chars
      s!"0x1{fraction}p{exponent (e + Int.ofNat (bitCount q) - 1) 2}"
    | _ => ""
  | _ =>
    let fraction := if precision > 0 then "." ++ String.ofList (List.replicate precision.toNat '0') else ""
    s!"0x0{fraction}p+00"

inductive Format where
  | binary | fractionHex | hex

def append (initial : List UInt8) (x : State) (format : Format) (precision : Int) : List UInt8 :=
  let text := match x.magnitude with
    | .infinity => if x.negative then "-Inf" else "+Inf"
    | _ =>
      (if x.negative then "-" else "") ++
      match format with
      | .binary => fmtB x
      | .fractionHex => fmtP x
      | .hex => fmtX x precision
  initial ++ text.toUTF8.data.toList

def text (x : State) (format : Format) (precision : Int) : List UInt8 :=
  append [] x format precision

private def half : State := ⟨.finite 1 (-1),true,5,0,0⟩
private def negativeZero : State := ⟨.zero,true,0,0,0⟩
private def infinity : State := ⟨.infinity,false,17,0,0⟩

theorem fmtB_half : fmtB half = "16p-5" := rfl
theorem fmtP_half : fmtP half = "0x.8p+0" := rfl
theorem fmtX_zero : fmtX negativeZero 2 = "0x0.00p+00" := rfl
theorem append_infinity : append [255] infinity .binary 0 = [255,43,73,110,102] := rfl
theorem text_signedZero : text negativeZero .binary 0 = [45,48] := rfl

end GoLean.Math.Big.FloatBinaryFormat
