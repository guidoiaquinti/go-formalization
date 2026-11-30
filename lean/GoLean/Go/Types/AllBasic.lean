import GoLean.Go.Types.BasicPredicates

namespace GoLean.Go.Types.AllBasic

abbrev Flags := BitVec 8

/-- Non-parameter operands use the delegated Underlying basic view. A parameter
    carries either no specific terms or the basic views of its specific terms. -/
inductive Subject where
  | underlying (basic : Option Flags)
  | parameter (terms : List (Option Flags))
  | underlyingPanics

private def matchesMask (mask : Flags) (basic : Option Flags) : Bool :=
  let underlying := basic.map BasicPredicates.Underlying.basic |>.getD .other
  (BasicPredicates.isBasic ⟨none, .other, 0, underlying⟩ mask).getD false

/-- go/types/predicates.go:57 calls the term predicate on nil when a parameter
    has no specific terms. A nonempty list must match at every element. -/
def allBasic (subject : Subject) (mask : Flags) : Option Bool :=
  match subject with
  | .underlying basic => some (matchesMask mask basic)
  | .parameter [] => some false
  | .parameter (first :: rest) => some ((first :: rest).all (matchesMask mask))
  | .underlyingPanics => none

def allBoolean (s : Subject) := allBasic s 1
def allInteger (s : Subject) := allBasic s 2
def allUnsigned (s : Subject) := allBasic s 4
def allNumeric (s : Subject) := allBasic s 26
def allString (s : Subject) := allBasic s 32
def allOrdered (s : Subject) := allBasic s 42
def allNumericOrString (s : Subject) := allBasic s 58

theorem allBasic_no_specific (mask : Flags) : allBasic (.parameter []) mask = some false := rfl

theorem allBasic_pair (a b mask : Flags) :
    allBasic (.parameter [some a, some b]) mask =
      some ((a &&& mask != 0) && (b &&& mask != 0)) := by
  simp [allBasic, matchesMask, BasicPredicates.isBasic]

theorem allBasic_rejects_nonbasic (rest : List (Option Flags)) (mask : Flags) :
    allBasic (.parameter (none :: rest)) mask = some false := rfl

theorem allBoolean_mask (s : Subject) : allBoolean s = allBasic s 1 := rfl
theorem allInteger_mask (s : Subject) : allInteger s = allBasic s 2 := rfl
theorem allUnsigned_mask (s : Subject) : allUnsigned s = allBasic s 4 := rfl
theorem allNumeric_mask (s : Subject) : allNumeric s = allBasic s 26 := rfl
theorem allString_mask (s : Subject) : allString s = allBasic s 32 := rfl
theorem allOrdered_mask (s : Subject) : allOrdered s = allBasic s 42 := rfl
theorem allNumericOrString_mask (s : Subject) : allNumericOrString s = allBasic s 58 := rfl

end GoLean.Go.Types.AllBasic
