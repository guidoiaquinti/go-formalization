import GoDiff.Math.Bits.Tuple
import GoLean.Go.Doc.ExampleSuffix

open GoLean.Go.Doc

private def encode (bytes : List Nat) : String :=
  String.intercalate "," (bytes.map toString)

def main : IO Unit := runTuple fun row => do
  let index :: bytes := row | throw (IO.userError "missing split index")
  let name := bytes.map Int.toNat
  let split := match splitExampleName name index with
    | .error () => "panic"
    | .ok result => s!"{encode result.prefixBytes}:{encode result.suffixBytes}:{result.accepted}"
  return s!"{isExampleSuffix name} {split}"
