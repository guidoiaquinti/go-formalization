namespace GoLean.Crypto.Internal.Fips140.Ecdh

inductive ExchangeIndicator where
  | unset
  | approved
  | nonApproved
  deriving DecidableEq

/-- Go 1.27.0 crypto/internal/fips140/ecdh/ecdh.go:233–237 and
crypto/internal/fips140/indicator.go:52–56. The self-test is a prerequisite.
A successful self-test leads to recording approval before delegation. -/
def approvedExchange (selfTest : Except String Unit) (prior : ExchangeIndicator)
    (delegate : ExchangeIndicator → α) : Except String α := do
  let () ← selfTest
  let indicator := if prior == .unset then .approved else prior
  return delegate indicator

theorem approvedExchange_marksUnset (delegate : ExchangeIndicator → α) :
    approvedExchange (.ok ()) .unset delegate = .ok (delegate .approved) := rfl

theorem approvedExchange_preservesNonApproved (delegate : ExchangeIndicator → α) :
    approvedExchange (.ok ()) .nonApproved delegate = .ok (delegate .nonApproved) := rfl

end GoLean.Crypto.Internal.Fips140.Ecdh
