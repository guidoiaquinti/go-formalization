import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.JsontextReadToken

open GoLean.Encoding.Json

def trace (input : List Nat) (offset : Nat) (stack : TokenStack.Machine) :
    Nat → List String
  | 0 => []
  | fuel + 1 =>
    match readJsontextToken input offset stack with
    | .error err => [s!"{err}@{offset}"]
    | .ok (kind, next, state) => s!"{kind}@{next}" :: trace input next state fuel

def main : IO Unit := runTuple fun row => do
  let _ :: bytes := row | throw (IO.userError "expected a row marker")
  return String.intercalate " " (trace (bytes.map Int.toNat) 0 {} (bytes.length + 1))
