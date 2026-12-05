import GoLean.Go.Token.TreeNodeState

namespace GoLean.Go.Token

/-- The pinned compile-time debugging guard in tree.go is false. -/
def nodeCheck (_node _parent : Nat) : Unit := ()

theorem nodeCheck_returns (id parent : Nat) : nodeCheck id parent = () := rfl

/-- Validates stored metadata in the order used by Go 1.27.0. -/
def nodeCheckBalance (left right : Option Int) (height balance : Int) : String :=
  let (expectedHeight, expectedBalance) := nodeUpdate left right
  if expectedBalance != balance then "bad node.balance"
  else if expectedBalance < -2 || expectedBalance > 2 then
    s!"node.balance out of range: {expectedBalance}"
  else if expectedHeight != height then "bad node.height"
  else "ok"

theorem nodeCheckBalance_leaf : nodeCheckBalance none none 0 0 = "ok" := rfl

end GoLean.Go.Token
