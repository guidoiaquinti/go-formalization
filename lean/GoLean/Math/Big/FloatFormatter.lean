import GoLean.Math.Big.FloatBinaryFormat
import GoLean.Math.Big.FloatTextWrappers

namespace GoLean.Math.Big.FloatFormatter

open FloatState (State)
open DecimalRound (Decimal round)
open RoundShortest (decimalOfDyadic roundShortest)
open FloatDecimalFormat (fmtE fmtF)

private def asText (bytes : List Nat) : String := String.ofList (bytes.map Char.ofNat)

private def repeatChar (c : Char) (n : Nat) : String :=
  String.ofList (List.replicate n c)

private def spelling (x : State) (verb : Char) (precision : Int) : String :=
  match x.magnitude with
  | .infinity => if x.negative then "-Inf" else "+Inf"
  | _ =>
    let sign := if x.negative then "-" else ""
    if verb == 'b' then sign ++ FloatBinaryFormat.fmtB x
    else if verb == 'p' then sign ++ FloatBinaryFormat.fmtP x
    else if verb == 'x' then sign ++ FloatBinaryFormat.fmtX x precision
    else
      let (d, signif, exp) := match x.magnitude with
        | .finite n scale => (decimalOfDyadic n scale, n, scale + Int.ofNat (n.log2+1))
        | _ => (⟨[],0,0⟩,0,0)
      let scientific := verb == 'e' || verb == 'E'
      let fixed := verb == 'f'
      let shortest := precision < 0
      let requested := if !scientific && !fixed && precision == 0 then 1 else precision
      let decimal := if shortest then roundShortest d signif x.precision exp
        else round d (if scientific then requested+1 else if fixed then d.exponent+requested else requested)
      let digits : Int := Int.ofNat decimal.used
      let p := if shortest then digits else requested
      let outs :=
        if scientific then fmtE [] verb.toNat (if shortest then digits-1 else p) decimal
        else if fixed then fmtF [] (if shortest then max 0 (digits-decimal.exponent) else p) decimal
        else
          let cutoff := if shortest then 6
            else if p > digits && digits >= decimal.exponent then digits else p
          let exp := decimal.exponent-1
          if exp < -4 || exp >= cutoff then
            fmtE [] (if verb == 'G' then 69 else 101) (min p digits-1) decimal
          else
            let p := if p > decimal.exponent then digits else p
            fmtF [] (max 0 (p-decimal.exponent)) decimal
      sign ++ asText outs

structure Flags where
  plus : Bool
  space : Bool
  minus : Bool
  zero : Bool

/-- Go 1.27.0 math/big/ftoa.go:464–539. Direct fmt.State receives
    four relevant flags, a width, and an optional precision. -/
def format (x : State) (verb : Char) (width : Nat) (precision : Option Nat)
    (flags : Flags) : String :=
  let verb := if verb == 'F' then 'f' else if verb == 'v' then 'g' else verb
  if !(['e','E','f','b','p','x','g','G'].contains verb) then
    s!"%!{verb}(*big.Float={asText (FloatTextWrappers.general x false)})"
  else
    let prec := match precision with
      | some p => Int.ofNat p
      | none => if verb == 'g' || verb == 'G' then -1 else 6
    let original := spelling x verb prec
    let leading := original.toList.head?
    let (sign,body) :=
      if leading == some '-' then ("-", String.ofList original.toList.tail)
      else if leading == some '+' then (if flags.space then " " else "+", String.ofList original.toList.tail)
      else (if flags.plus then "+" else if flags.space then " " else "", original)
    let count := width - sign.length - body.length
    let inf := match x.magnitude with | .infinity => true | _ => false
    if flags.zero && !inf then sign ++ repeatChar '0' count ++ body
    else if flags.minus then sign ++ body ++ repeatChar ' ' count
    else repeatChar ' ' count ++ sign ++ body

theorem format_negative_zero :
    format ⟨.zero,true,64,0,0⟩ 'v' 5 none ⟨false,false,false,true⟩ = "-0000" := rfl

theorem format_space_infinity :
    format ⟨.infinity,false,64,0,0⟩ 'f' 6 none ⟨true,true,false,true⟩ = "   Inf" := rfl

end GoLean.Math.Big.FloatFormatter
