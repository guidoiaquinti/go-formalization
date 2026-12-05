import GoDiff.Math.Bits.Tuple
import GoLean.Go.Token.SearchInts

def main : IO Unit := runTuple fun row => do
  let target :: values := row | throw (IO.userError "expected search target and sorted values")
  return toString (GoLean.Go.Token.searchInts values.toArray target)
