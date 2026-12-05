import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Internal.Fips140.Ecdh.ApprovedExchange

open GoLean.Crypto.Internal.Fips140.Ecdh

def main : IO Unit := runTuple fun row => do
  let [state, outcome] := row | throw (IO.userError "expected indicator and delegate outcome")
  let prior := if state == 0 then ExchangeIndicator.unset else
    if state == 1 then .approved else .nonApproved
  match approvedExchange (.ok ()) prior (fun indicator => (indicator == .approved, outcome)) with
  | .error message => return message
  | .ok (approved, result) => return s!"{approved} {result}"
