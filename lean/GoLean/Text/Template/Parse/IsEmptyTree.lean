import GoLean.Bytes.TrimSpace

namespace GoLean.Text.Template.Parse

mutual
  inductive EmptyTreeNode where
    | nilInterface
    | comment
    | text (bytes : Option (List (BitVec 8)))
    | list (children : Option EmptyTreeChildren)
    | action
    | ifNode
    | range
    | template
    | withNode
    | unsupported

  inductive EmptyTreeChildren where
    | nil
    | cons (first : EmptyTreeNode) (rest : EmptyTreeChildren)
end

mutual
  /-- Go 1.27.0, src/text/template/parse/parse.go:296–320.
  Treat nil interfaces separately from typed nil pointers. The source
  examines text and list pointers only, while the other known kinds
  return a constant regardless of their receiver fields. -/
  def isEmptyTree : EmptyTreeNode → Option Bool
    | .nilInterface | .comment => some true
    | .text (some bytes) =>
      some (((GoLean.Bytes.trimSpace bytes 0).map Prod.fst).getD []).isEmpty
    | .list (some children) => isEmptyTreeChildren children
    | .action | .ifNode | .range | .template | .withNode => some false
    | .text none | .list none | .unsupported => none

  private def isEmptyTreeChildren : EmptyTreeChildren → Option Bool
    | .nil => some true
    | .cons first rest =>
      match isEmptyTree first with
      | some true => isEmptyTreeChildren rest
      | other => other
end

private def EmptyTreeChildren.toList : EmptyTreeChildren → List EmptyTreeNode
  | .nil => []
  | .cons first rest => first :: rest.toList

/-- Among the successful true values, the first false or failure
determines the result without using any later child. -/
private def firstNonempty : List (Option Bool) → Option Bool
  | [] => some true
  | some true :: rest => firstNonempty rest
  | x :: _ => x

theorem isEmptyTree_list (children : EmptyTreeChildren) :
    isEmptyTree (.list (some children)) =
      firstNonempty (children.toList.map isEmptyTree) := by
  cases children with
  | nil => rfl
  | cons first rest =>
    have ih := isEmptyTree_list rest
    change isEmptyTreeChildren rest = _ at ih
    change isEmptyTreeChildren (.cons first rest) =
      firstNonempty (isEmptyTree first :: rest.toList.map isEmptyTree)
    cases h : isEmptyTree first with
    | none => simp [isEmptyTreeChildren, firstNonempty, h]
    | some empty =>
      cases empty with
      | false => simp [isEmptyTreeChildren, firstNonempty, h]
      | true => simpa [isEmptyTreeChildren, firstNonempty, h] using ih
termination_by structural children

theorem isEmptyTree_text (bytes : List (BitVec 8)) :
    isEmptyTree (.text (some bytes)) =
      some (match GoLean.Bytes.trimSpace bytes 0 with
      | none => true
      | some (trimmed, _) => trimmed.isEmpty) := by
  cases h : GoLean.Bytes.trimSpace bytes 0 <;> simp [isEmptyTree, h]

theorem isEmptyTree_terminal :
    isEmptyTree .nilInterface = some true ∧ isEmptyTree .comment = some true ∧
    isEmptyTree .action = some false ∧ isEmptyTree .ifNode = some false ∧
    isEmptyTree .range = some false ∧ isEmptyTree .template = some false ∧
    isEmptyTree .withNode = some false ∧ isEmptyTree (.text none) = none ∧
    isEmptyTree (.list none) = none ∧ isEmptyTree .unsupported = none :=
  ⟨rfl, rfl, rfl, rfl, rfl, rfl, rfl, rfl, rfl, rfl⟩

end GoLean.Text.Template.Parse
