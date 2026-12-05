namespace GoLean.Unique

inductive CloneType where
  | string
  | other
  | record (fields : List (Nat × CloneType))
  | array (count size alignment : Nat) (element : CloneType)
  deriving Inhabited

private def alignUp (n alignment : Nat) : Nat :=
  (n+alignment-1)/alignment*alignment

mutual
  private def offsetsAt (base : Nat) (t : CloneType) : List Nat :=
    match t with
    | .string => [base]
    | .other => []
    | .record fields => fieldsAt base fields
    | .array count size alignment element => arrayAt count base size alignment element
  termination_by (sizeOf t, 0)
  decreasing_by all_goals simp_wf <;> omega

  private def fieldsAt (base : Nat) (fields : List (Nat × CloneType)) : List Nat :=
    match fields with
    | [] => []
    | (offset, t)::rest => offsetsAt (base+offset) t ++ fieldsAt base rest
  termination_by (sizeOf fields, 0)
  decreasing_by all_goals simp_wf <;> omega

  private def arrayAt (count base size alignment : Nat) (element : CloneType) : List Nat :=
    match count with
    | 0 => []
    | n+1 => offsetsAt base element ++ arrayAt n (alignUp (base+size) alignment) size alignment element
  termination_by (sizeOf element, count+1)
  decreasing_by all_goals simp_wf <;> omega
end

/-- Go 1.27.0 unique/clone.go:56–69. Offsets and sizes come from the
ABI descriptor. The offset arithmetic is assumed not to overflow. -/
def buildStructCloneSeq (fields : List (Nat × CloneType)) (base : Nat) (prior : List Nat) : List Nat :=
  prior ++ fieldsAt base fields

/-- Go 1.27.0 unique/clone.go:72–90. Alignment rounds the absolute
offset, including a caller-supplied base. -/
def buildArrayCloneSeq (count size alignment : Nat) (element : CloneType)
    (base : Nat) (prior : List Nat) : List Nat :=
  prior ++ arrayAt count base size alignment element

/-- Go 1.27.0 unique/clone.go:38–53. Nil and indirect kinds yield no offsets. -/
def makeCloneSeq (t : Option CloneType) : List Nat :=
  match t with
  | none => []
  | some t => offsetsAt 0 t

theorem makeCloneSeq_nil : makeCloneSeq none = [] := rfl
theorem buildStructCloneSeq_empty (base : Nat) (prior : List Nat) :
    buildStructCloneSeq [] base prior = prior := by simp [buildStructCloneSeq, fieldsAt]
theorem buildArrayCloneSeq_empty (size align base : Nat) (t : CloneType) (prior : List Nat) :
    buildArrayCloneSeq 0 size align t base prior = prior := by simp [buildArrayCloneSeq, arrayAt]

end GoLean.Unique
