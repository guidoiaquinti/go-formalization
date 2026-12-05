import GoDiff.Math.Bits.Tuple
import GoLean.Fmt.ArgumentDiagnostics

open GoLean.Fmt

private def hex (data : List Nat) : String :=
  let digits := "0123456789abcdef".toList.toArray
  String.ofList (data.flatMap fun byte => [digits[byte/16]!, digits[byte%16]!])

def main : IO Unit := runTuple fun row => do
  let verb :: bytes := row
    | throw (IO.userError "expected fmt diagnostic input")
  let prefixBytes := bytes.map Int.toNat
  let bound := verb % 33
  let types : List (Option String) := [none, some "int", some "*int", some "interface {}",
    some "map[string]int", some ("[" ++ toString bound ++ "]uint8")]
  let diagnostics := [ppBadArgNum prefixBytes verb, ppMissingArg prefixBytes verb] ++
    types.map (ppUnknownType prefixBytes)
  let integer := some ("int", [52, 50])
  let reflected := some ("bool", [116, 114, 117, 101])
  let method := some ("fmt.goLeanDiagnosticString", [114, 97, 119])
  let cases := [(none, none), (integer, reflected), (none, reflected), (method, none)]
  let verbRows := cases.map fun (arg, value) =>
    let (text, erroring) := ppBadVerb prefixBytes verb arg value
    hex text ++ "," ++ toString erroring
  let panicRows := [(false, false, false), (true, false, false), (true, true, true),
      (true, false, true)].map fun (raised, nilPointer, panicking) =>
    let method := if verb % 2 == 0 then "String" else "Format"
    let payload := if raised then some [98, 111, 111, 109] else none
    let (text, rethrow, active, width, precision) :=
      ppCatchPanic prefixBytes verb method payload nilPointer panicking 11 7
    String.intercalate "," [hex text, toString rethrow, toString active,
      toString width, toString precision]
  return String.intercalate "|" (diagnostics.map hex ++ verbRows ++ panicRows)
