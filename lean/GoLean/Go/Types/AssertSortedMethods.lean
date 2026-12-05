namespace GoLean.Go.Types.AssertSortedMethods

/-- Go 1.27.0, go/types/typeset.go:359–366. The pinned compile-time
debug constant is false (go/types/check.go:23), so the assertion
panics before inspecting any method identity. -/
def assertSortedMethods (_methods : List Nat) : Except String Unit :=
  .error "assertSortedMethods called outside debug mode"

theorem assertSortedMethods_nonDebug (methods : List Nat) :
    assertSortedMethods methods = .error "assertSortedMethods called outside debug mode" := rfl

end GoLean.Go.Types.AssertSortedMethods
