import GoDiff.Math.Bits.Tuple
import GoLean.Net.Internal.Socktest.Cookie

open GoLean.Net.Internal.Socktest

def main : IO Unit := runTuple fun row => do
  let [word] := row | throw (IO.userError "expected one cookie word")
  let cookie ← wordInput 64 word
  pure s!"{(cookieFamily cookie).toNat} {(cookieType cookie).toNat} {(cookieProtocol cookie).toNat}"
