namespace GoLean.Fmt

/-- Go 1.27.0 fmt/errors.go:70–94. Error operands are represented by
identities; none denotes a nil operand or a nil slice as appropriate. -/
structure WrappedError where
  message : String
  child : Option Nat

structure WrappedErrors where
  message : String
  children : Option (List (Option Nat))

def wrapErrorError (e : WrappedError) := e.message
def wrapErrorUnwrap (e : WrappedError) := e.child
def wrapErrorsError (e : WrappedErrors) := e.message
def wrapErrorsUnwrap (e : WrappedErrors) := e.children

inductive ErrorResult where
  | plain (message : String)
  | single (error : WrappedError)
  | multiple (error : WrappedErrors)

/-- Go 1.27.0 fmt/errors.go:23–68, with the printer's output and wrapped
argument indices supplied by the formatting layer. -/
def errorf (message : String) (wrapped : List Nat) (reordered : Bool)
    (operands : List (Option Nat)) : ErrorResult :=
  match wrapped with
  | [] => .plain message
  | [i] => .single ⟨message, operands[i]?.join⟩
  | _ =>
    let ordered := if reordered then wrapped.mergeSort (· ≤ ·) else wrapped
    let ids := ordered.foldl (fun (previous, ids) i =>
      if previous == some i then (previous, ids)
      else
        let child := operands[i]?.join
        (some i, if child.isSome then child :: ids else ids)) (none, [])
    .multiple ⟨message, if ids.2.isEmpty then none else some ids.2.reverse⟩

/-- Go 1.27.0 fmt/errors.go:35–68. The internal helper returns nil
only when there are no operands and no percent byte in the original format. -/
def privateErrorf (format : String) (message : String) (wrapped : List Nat) (reordered : Bool)
    (operands : List (Option Nat)) : Option ErrorResult :=
  if operands.isEmpty && !format.toList.contains '%' then none
  else some (errorf message wrapped reordered operands)

theorem privateErrorf_plain_fast_path (format message : String)
    (noPercent : '%' ∉ format.toList) :
    privateErrorf format message [] false [] = none := by
  simp [privateErrorf, noPercent]

theorem wrapErrorError_message (m : String) (c : Option Nat) : wrapErrorError ⟨m,c⟩ = m := rfl
theorem wrapErrorUnwrap_child (m : String) (c : Option Nat) : wrapErrorUnwrap ⟨m,c⟩ = c := rfl
theorem wrapErrorsError_message (m : String) (c : Option (List (Option Nat))) : wrapErrorsError ⟨m,c⟩ = m := rfl
theorem wrapErrorsUnwrap_children (m : String) (c : Option (List (Option Nat))) : wrapErrorsUnwrap ⟨m,c⟩ = c := rfl
theorem errorf_noWrap (m : String) (r : Bool) (a : List (Option Nat)) :
    errorf m [] r a = .plain m := rfl

end GoLean.Fmt
