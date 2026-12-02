import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.MakeStructFields

open GoLean.Encoding.Json

private def candidate (name : String) (path : List Nat) (explicit : Bool := false) :
    StructFieldCandidate := ⟨name, path, explicit⟩

private def pathText (path : List Nat) : String := String.intercalate "." (path.map toString)

def main : IO Unit := runTuple fun row => do
  let [index] := row | throw (IO.userError "expected struct fixture index")
  let left := [candidate "X" [0, 0], candidate "A" [0, 1]]
  let right := [candidate "X" [1, 0] true, candidate "B" [1, 1]]
  let z := candidate "Z" [2]
  let (fields, fallbacks) := match index with
    | 0 => (z :: (left ++ right), [])
    | 1 => (z :: (left ++ [candidate "X" [1, 0], candidate "C" [1, 1]]), [])
    | 2 => (candidate "X" [2] :: (left ++ right), [])
    | 3 => ([candidate "x" [0] true, candidate "x" [1] true], [])
    | 4 => ([], [[1], [0, 0]])
    | 5 => ([], [[0], [1]])
    | _ => ([candidate "Z" [1]], [[0, 0]])
  let (fields, fallback) := makeStructFields fields fallbacks
  let parts := fields.map fun (id, field) => s!"{field.name}:{id}:{pathText field.path}"
  return String.intercalate "," parts ++ "|" ++ (fallback.map pathText).getD "-"
