import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.CompareObjectMember

def main : IO Unit := runTuple fun row => do
  let a :: b :: c :: tail := row | throw (IO.userError "missing member lengths")
  let bytes := tail.map Int.toNat
  let x := bytes.take a.toNat
  let xb := (bytes.drop a.toNat).take b.toNat
  let rest := bytes.drop (a.toNat + b.toNat)
  return toString (GoLean.Encoding.Json.compareObjectMember x xb
    (rest.take c.toNat) (rest.drop c.toNat))
