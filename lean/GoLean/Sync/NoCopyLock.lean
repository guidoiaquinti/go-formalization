namespace GoLean.Sync

/-- Go 1.27.0 sync/cond.go:123. The marker method returns normally
without inspecting or dereferencing its receiver. -/
def noCopyLock (_receiver : Option Unit) : Except Unit Unit :=
  .ok ()

theorem noCopyLock_returns (receiver : Option Unit) :
    noCopyLock receiver = .ok () := rfl

/-- Go 1.27.0 sync/cond.go:124. Unlock is also a no-op on either receiver. -/
def noCopyUnlock (_receiver : Option Unit) : Except Unit Unit :=
  .ok ()

theorem noCopyUnlock_returns (receiver : Option Unit) :
    noCopyUnlock receiver = .ok () := rfl

end GoLean.Sync
