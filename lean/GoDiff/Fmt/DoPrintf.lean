import GoDiff.Math.Bits.Tuple
import GoLean.Fmt.DoPrintf

open GoLean.Fmt

def main : IO Unit := runTuple fun row => do
  let length :: raw := row
    | throw (IO.userError "expected fmt printf input")
  let format := (raw.take length.toNat).map Int.toNat
  let args := (raw.drop length.toNat).map fun n =>
    if n == 100 then PrintOperand.string [195,169,255] else .integer n
  let (text, wrapped, reordered) := ppDoPrintf format args
  let digits := "0123456789abcdef".toList.toArray
  let hex := fun data : List Nat =>
    String.ofList (data.flatMap fun byte => [digits[byte/16]!, digits[byte%16]!])
  let direct := String.intercalate "," ([hex (58 :: text), toString reordered] ++ wrapped.map toString)
  let writers : List (List Nat → Nat × Nat) :=
    [fun bytes => (bytes.length, 0), fun bytes => (bytes.length/2, 1),
     fun bytes => (bytes.length/2, 0), fun _ => (0, 1)]
  let writes := writers.map fun write =>
    let (bytes, count, err) := fprintf write format args
    String.intercalate "," [hex bytes, toString count, toString err, "1"]
  let stdout := [printfStdout (fun bytes => (bytes.length, 0)) format args,
    printfStdout (fun _ => (0, 1)) format args]
  let stdoutRows := stdout.map fun (bytes, count, err) =>
    String.intercalate "," [hex (bytes.take count), toString count, toString err]
  return String.intercalate "|" ([direct, hex (sprintf format args), hex (appendf [255, 0] format args)] ++
    writes ++ stdoutRows)
