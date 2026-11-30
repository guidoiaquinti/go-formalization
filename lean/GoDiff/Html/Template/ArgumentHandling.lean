import GoLean.Html.Template.ArgumentHandling
import GoDiff.Math.Bits.Tuple

open GoLean.Html.Template.ArgumentHandling

private def args : List Nat → List Arg
  | kind :: payload :: depth :: nilAt :: tail => ⟨kind,payload,depth,nilAt⟩ :: args tail
  | _ => []

private def encode (str : String) : String :=
  String.intercalate "," (str.toUTF8.data.toList.map (fun b => toString b.toNat))

private def describe (arg : Arg) : String :=
  let nil := arg.depth != 0 && arg.nilAt != 0
  s!"{arg.kind},{if nil then toString (-1 : Int) else toString arg.payload},{arg.depth},{arg.nilAt}"

private def collection (arguments : List Arg) : String := String.intercalate ":" (arguments.map describe)

def main : IO Unit := runTuple fun row => do
  let count :: data := row | throw (IO.userError "expected argument count")
  let input := (args (data.map Int.toNat)).take count.toNat
  let (evaluated, evaluatedArgs) := evalArgs input
  let (str, content, converted) := stringify input
  return String.intercalate "|" [
    collection (input.map indirect), collection (input.map indirectToStringerOrError),
    collection (input.map indirectToJSONMarshaler),
    encode evaluated, collection evaluatedArgs, encode str, toString content, collection converted,
    encode (commentEscaper input)]
