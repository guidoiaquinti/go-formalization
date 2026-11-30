namespace GoLean.Go.Types.UnionTerms

structure Term where
  tilde : Bool
  typeId : Nat
  deriving DecidableEq

def newTerm (tilde : Bool) (typeId : Nat) : Term := ⟨tilde, typeId⟩
def termTilde (t : Term) : Bool := t.tilde
def termType (t : Term) : Nat := t.typeId

private def typeText : Nat → String
  | 1 => "int"
  | 2 => "string"
  | 3 => "*int"
  | _ => "bool"

def termString (t : Option Term) : String :=
  match t with
  | none => "∅"
  | some t => if t.typeId == 0 then "𝓤"
    else (if t.tilde then "~" else "") ++ typeText t.typeId

def newUnion (terms : List Nat) : Option (List Nat) :=
  if terms.isEmpty then none else some terms

def unionLen (terms : List Nat) : Nat := terms.length
def unionTerm (terms : List Nat) (index : Int) : Option Nat :=
  if index < 0 then none else terms[index.toNat]?
def unionTerms (terms : List Nat) (stop : Nat) : List Nat := terms.take (stop + 1)
def unionUnderlying (identity : Nat) : Nat := identity
def unionString (terms : List Term) : String :=
  String.intercalate " | " (terms.map (fun t => termString (some t)))

theorem newTerm_fields : newTerm true 2 = ⟨true, 2⟩ := rfl
theorem termTilde_true : termTilde ⟨true, 1⟩ = true := rfl
theorem termType_identity : termType ⟨false, 2⟩ = 2 := rfl
theorem termString_nil : termString none = "∅" := rfl
theorem newUnion_empty : newUnion [] = none := rfl
theorem unionLen_single : unionLen [8] = 1 := rfl
theorem unionTerm_negative : unionTerm [1] (-1) = none := rfl
theorem unionTerms_first : unionTerms [1, 2] 0 = [1] := rfl
theorem unionUnderlying_self (identity : Nat) : unionUnderlying identity = identity := rfl
theorem unionString_order : unionString [⟨true, 1⟩, ⟨false, 2⟩] = "~int | string" := by decide

end GoLean.Go.Types.UnionTerms
