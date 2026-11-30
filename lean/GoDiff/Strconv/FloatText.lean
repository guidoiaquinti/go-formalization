import GoLean.Strconv.FloatText
import GoDiff.Math.Bits.Tuple

open GoLean.Strconv.FloatText

private def wire (s : Bytes) : String := String.intercalate "," (s.map toString)

def main : IO Unit := runTuple fun row => do
  let mant :: mbits :: exp :: xprec :: xfmt :: neg :: dp :: prec :: fmt :: shortest ::
      dstLen :: tail := row
    | throw (IO.userError "expected float text fixture")
  let dst := (tail.take dstLen.toNat).map Int.toNat
  let digits := (tail.drop dstLen.toNat).map Int.toNat
  let word ← wordInput 64 mant
  return String.intercalate "|" [
    wire (fmtB dst (neg != 0) word exp),
    wire (fmtX dst xprec xfmt.toNat (neg != 0) word exp mbits.toNat),
    wire (fmtEFG dst (neg != 0) digits dp prec fmt.toNat (shortest != 0))]
