namespace GoLean.Go.Types.ArrayPtrDeref

/-- The result of resolving the aliases of the original descriptor.
The second projection contains an array identity only when the base
of a pointer has an array as its underlying type. -/
inductive Resolved where
  | nonpointer
  | pointer (underlyingArray : Option Nat)

/-- Go 1.27.0, go/types/builtins.go:1151–1158. The original
descriptor is retained even if alias resolution succeeds but the
pointer/array test fails. -/
def arrayPtrDeref (original : Nat) (resolved : Resolved) : Nat :=
  match resolved with
  | .pointer (some array) => array
  | _ => original

theorem arrayPtrDeref_array (original array : Nat) :
    arrayPtrDeref original (.pointer (some array)) = array := rfl
theorem arrayPtrDeref_nonarray (original : Nat) :
    arrayPtrDeref original (.pointer none) = original := rfl
theorem arrayPtrDeref_nonpointer (original : Nat) :
    arrayPtrDeref original .nonpointer = original := rfl

end GoLean.Go.Types.ArrayPtrDeref
