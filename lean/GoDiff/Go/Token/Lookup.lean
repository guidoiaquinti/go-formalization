import GoDiff.Math.Bits.Tuple
import GoLean.Go.Token.Lookup
import GoLean.Go.Types.ObjectID

def main : IO Unit := runTuple fun row => do
  let _ :: ident := row | throw (IO.userError "expected case marker and identifier bytes")
  let bytes := ident.map Int.toNat
  return s!"{GoLean.Go.Token.tokenLookup bytes} {GoLean.Go.Token.isKeyword bytes} {GoLean.Go.Token.isIdentifier bytes} {GoLean.Go.Types.ObjectID.isExported bytes}"
