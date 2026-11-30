import GoLean.Strconv.FormatHelpers
import GoDiff.Math.Bits.Tuple

open GoLean.Strconv
open GoLean.Strconv.FormatHelpers

private def wire (list : List Nat) : String :=
  String.intercalate "," (list.map toString)

private def optWire (list : Option (List Nat)) : String :=
  list.map (fun b => "x" ++ wire b) |>.getD "nil"

def main : IO Unit := runTuple fun row => do
  let raw :: base :: negative :: appendMode :: length :: width :: dWidth :: scale ::
      smallInput :: e2 :: e10 :: nilBuf :: data := row
    | throw (IO.userError "expected integer formatting helper fixture")
  let word ← wordInput 64 raw
  let bytes := data.map Int.toNat
  let buf : FormatBuffer := ⟨if nilBuf != 0 then none else some bytes, length.toNat⟩
  let formatted := formatBits buf word base (negative != 0) (appendMode != 0)
  let runtime := runtimeFormatBase10 (bytes.take length.toNat) word
  let (dp, nd, out) := setDigits (bytes.take length.toNat) word scale dWidth.toNat
  let mix := match formatted with
    | none => "panic"
    | some result =>
      s!"{optWire result.output}:{wire result.text}:{optWire result.backing}:{result.reused}"
  let tail := match runtime with
    | none => "panic"
    | some (off, written) => s!"{off}:{wire written}"
  return String.intercalate "|" [
    toString (numDigits word), toString (log10Pow2 e2), toString (log2Pow10 e10),
    optWire (small smallInput), wire (formatBase10 word width.toNat),
    tail, s!"{dp}:{nd}:{wire out}", mix]
