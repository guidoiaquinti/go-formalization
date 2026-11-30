import GoLean.Encoding.Json.WrappedErrors
import GoLean.Strconv.QuoteRune
import GoDiff.Math.Bits.Tuple

open GoLean.Encoding.Json.WrappedErrors

private def encode (value : Bytes) : String :=
  "x" ++ String.ofList (value.flatMap fun byte =>
    (GoLean.Strconv.QuoteRune.hexDigits 2 byte).map Char.ofNat)

def main : IO Unit := runTuple fun row => do
  let receiver :: mode :: kind :: actionLen :: valueLen :: raw := row
    | throw (IO.userError "expected wrapper state and byte fields")
  let data ← raw.mapM fun b => (·.toNat) <$> wordInput 8 b
  let action := data.take actionLen.toNat
  let value := (data.drop actionLen.toNat).take valueLen.toNat
  let rawText := data.drop (actionLen.toNat + valueLen.toNat)
  let cause : Cause := ⟨mode.toNat, if mode == 1 || mode == 3 then some rawText else none⟩
  let io : Option IOError := if receiver == 0 then none else some ⟨action, cause⟩
  let num : Option NumError := if receiver == 0 then none else some ⟨action, value, cause⟩
  let syntactic := if receiver == 0 then none else some cause
  let kind := match kind with
    | 1 => InterfaceKind.ioError
    | 2 => .nilIOError
    | 3 => .wrappedIOError
    | 4 => .other
    | _ => .nilInterface
  let fields := [ioErrorError io, numErrorError num].map fun v => (v.map encode).getD "panic"
  let errors := [ioErrorUnwrap io, numErrorUnwrap num, syntacticErrorUnwrap syntactic].map
    fun v => (v.map toString).getD "panic"
  return String.intercalate " " (fields ++ errors ++ [toString (isIOError kind)])
