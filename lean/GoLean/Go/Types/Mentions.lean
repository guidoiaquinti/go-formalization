namespace GoLean.Go.Types.Mentions

mutual
  inductive TypeTree where
    | leaf (identityClass : Nat)
    | interface (embedded : TypeForest)
    | union (terms : TypeForest)

  inductive TypeForest where
    | empty
    | cons (first : TypeTree) (rest : TypeForest)
end

mutual
  /-- Go 1.27.0, go/types/instantiate.go:386–406. Only a concrete
  Interface or Union unfolds. Leaves carry the class used by Identical. -/
  def mentions : TypeTree → Nat → Bool
    | .leaf identity, query => identity == query
    | .interface embedded, query => mentionsAny embedded query
    | .union terms, query => mentionsAny terms query

  def mentionsAny : TypeForest → Nat → Bool
    | .empty, _ => false
    | .cons first rest, query => mentions first query || mentionsAny rest query
end

mutual
  /-- Collect all explicit leaf classes without a query or short-circuit. -/
  def leafClasses : TypeTree → List Nat
    | .leaf identity => [identity]
    | .interface embedded => forestClasses embedded
    | .union terms => forestClasses terms

  def forestClasses : TypeForest → List Nat
    | .empty => []
    | .cons first rest => leafClasses first ++ forestClasses rest
end

mutual
  theorem mentions_leaf_membership (tree : TypeTree) (query : Nat) :
      mentions tree query = true ↔ query ∈ leafClasses tree :=
    match tree with
    | .leaf identity => by
      simp only [mentions, leafClasses, beq_iff_eq, List.mem_singleton]
      exact eq_comm
    | .interface embedded => by
      exact mentions_any_membership embedded query
    | .union terms => by
      exact mentions_any_membership terms query

  theorem mentions_any_membership (forest : TypeForest) (query : Nat) :
      mentionsAny forest query = true ↔ query ∈ forestClasses forest :=
    match forest with
    | .empty => by simp [mentionsAny, forestClasses]
    | .cons first rest => by
      simp [mentionsAny, forestClasses, mentions_leaf_membership first query,
        mentions_any_membership rest query]
end

theorem leaf_identity (identity query : Nat) :
    mentions (.leaf identity) query = true ↔ identity = query := by
  simp [mentions]

theorem empty_interface (query : Nat) :
    mentions (.interface .empty) query = false := rfl

end GoLean.Go.Types.Mentions
