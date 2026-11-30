namespace GoLean.Go.Types.AliasMetadata

inductive TypeLink where
  | plain (id : Nat)
  | named (id underlying : Nat)
  | alias (id : Nat) (rhs : TypeLink)

private def linkId : TypeLink → Nat
  | .plain id | .named id _ | .alias id _ => id

private def terminal : TypeLink → Nat
  | .plain id | .named _ id => id
  | .alias _ link => terminal link

structure AliasView where
  identity : Nat
  object : Nat
  originObj : Nat
  origin : Nat
  rhs : TypeLink
  params : Option (List Nat)
  args : Option (List Nat)

def aliasObj (a : AliasView) : Nat := a.originObj
def aliasOrigin (a : AliasView) : Nat := a.origin
def aliasRhs (a : AliasView) : Nat := linkId a.rhs
def aliasUnderlying (a : AliasView) : Nat := terminal a.rhs
def aliasTypeParams (a : AliasView) : Option (List Nat) := a.params
def aliasTypeArgs (a : AliasView) : Option (List Nat) := a.args

/-- Binding stores the original parameter identities and writes each index. -/
def aliasSetTypeParams (a : AliasView) (params : List Nat) : AliasView × List (Nat × Nat) :=
  ({a with params := if params.isEmpty then none else some params}, params.zipIdx)

theorem aliasObj_stored (a : AliasView) : aliasObj a = a.originObj := rfl
theorem aliasOrigin_stored (a : AliasView) : aliasOrigin a = a.origin := rfl
theorem aliasRhs_stored (a : AliasView) : aliasRhs a = linkId a.rhs := rfl
theorem aliasUnderlying_terminal (a : AliasView) :
    aliasUnderlying {a with rhs := .alias 3 (.named 2 1)} = 1 := rfl
theorem aliasTypeParams_stored (a : AliasView) : aliasTypeParams a = a.params := rfl
theorem aliasTypeArgs_stored (a : AliasView) : aliasTypeArgs a = a.args := rfl
theorem aliasSetTypeParams_empty (a : AliasView) :
    aliasSetTypeParams a [] = ({a with params := none},[]) := rfl

end GoLean.Go.Types.AliasMetadata
