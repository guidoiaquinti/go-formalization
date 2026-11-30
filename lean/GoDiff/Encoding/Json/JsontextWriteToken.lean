import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.JsontextWriteToken

open GoLean.Encoding.Json

def trace (commaSpace : Bool) (out : List Nat) (stack : TokenStack.Machine) :
    List Nat → List String × List Nat
  | [] => ([], out)
  | kind :: remaining =>
    let (ok, next, state) := writeJsontextToken commaSpace out stack kind
    let (steps, final) := trace commaSpace next state remaining
    (s!"{if ok then "ok" else "syntax"}@{next.length}" :: steps, final)

def main : IO Unit := runTuple fun row => do
  let space :: kinds := row | throw (IO.userError "expected spacing flag")
  let (steps, final) := trace (space == 1) [] {} (kinds.map Int.toNat)
  return String.intercalate " " (steps ++ ["|"] ++ final.map toString)
