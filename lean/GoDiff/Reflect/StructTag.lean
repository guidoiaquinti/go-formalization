import GoDiff.Math.Bits.Tuple
import GoLean.Reflect.StructTag

open GoLean.Reflect.StructTag

private def bytes (data : List Nat) : String :=
  "[" ++ String.intercalate "," (data.map toString) ++ "]"

def main : IO Unit := runTuple fun row => do
  let len :: rest := row | throw (IO.userError "expected struct tag key length")
  let key := (rest.take len.toNat).map Int.toNat
  let tag := (rest.drop len.toNat).map Int.toNat
  let found := lookup tag key
  return (found.map bytes).getD "nil" ++ " " ++ bytes (get tag key)
