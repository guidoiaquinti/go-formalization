import GoDiff.Math.Bits.Tuple
import GoLean.Go.Token.TokenIsKeyword
import GoLean.Go.Token.PositionIsValid

def main : IO Unit := runTuple fun row => do
  let [tok] := row | throw (IO.userError "expected one signed token")
  return s!"{GoLean.Go.Token.tokenIsKeyword tok} {GoLean.Go.Token.tokenIsLiteral tok} {GoLean.Go.Token.tokenIsOperator tok} {GoLean.Go.Token.tokenPrecedence tok} {GoLean.Go.Token.tokenString tok} {GoLean.Go.Token.posIsValid tok}"
