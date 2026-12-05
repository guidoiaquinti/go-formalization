import GoDiff.Math.Bits.Tuple
import GoLean.Fmt.TextPadding

open GoLean.Fmt

private def hex (data : List Nat) : String :=
  let digits := "0123456789abcdef".toList.toArray
  String.ofList (data.flatMap fun byte => [digits[byte/16]!,digits[byte%16]!])

def main : IO Unit := runTuple fun row => do
  let width :: prec :: flags :: capacity :: n :: bytes := row
    | throw (IO.userError "expected fmt text padding input")
  let opts : TextOptions :=
    ⟨if flags.toNat.testBit 0 then some width else none,
     if flags.toNat.testBit 1 then some prec else none,
     flags.toNat.testBit 2,flags.toNat.testBit 3⟩
  let data := bytes.map Int.toNat
  let (p,cap) := writePadding opts [58] capacity.toNat n
  return String.intercalate "|" ([toString cap] ++
    [p,pad opts data,padString opts data,fmtBoolean opts false,fmtBoolean opts true,
     truncate opts data,truncateString opts data,fmtS opts data,fmtBs opts data].map hex)
