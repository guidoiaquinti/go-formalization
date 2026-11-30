namespace GoLean.Compiler.SyntaxExprShape

inductive AtomKind where
  | value | type | other

inductive OperatorKind where
  | mul | tilde | other
  deriving BEq

inductive NilExprKind where
  | paren | operation | index | list | value | type

inductive ExprShape where
  | absent
  | atom (id : Nat) (kind : AtomKind)
  | paren (id : Nat) (child : ExprShape)
  | operation (id : Nat) (op : OperatorKind) (left right : ExprShape)
  | index (id : Nat) (base subscript : ExprShape)
  | list (id : Nat) (storage : Option (List Nat × Nat))
  | typedNil (id : Nat) (kind : NilExprKind)

def exprID : ExprShape → Nat
  | .absent => 0
  | .atom id _ | .paren id _ | .operation id .. | .index id .. | .list id _ | .typedNil id _ => id

private def absent : ExprShape → Bool
  | .absent => true
  | _ => false

/-- A nil result denotes a dereference panic. ID zero denotes a nil interface. -/
def unparen : ExprShape → Option Nat
  | .paren _ child => unparen child
  | .typedNil _ .paren => none
  | expr => some (exprID expr)

/-- The outer option denotes normal return, the inner option slice nilness.
    The pair records element identities and capacity. -/
def unpackListExpr : ExprShape → Option (Option (List Nat × Nat))
  | .absent => some none
  | .list _ storage => some storage
  | .typedNil _ .list => none
  | expr => some (some ([exprID expr], 1))

/-- The operation visits the left operand first, then a non-nil right
    operand, and tests the operator only if neither operand suffices. -/
def isTypeElem : ExprShape → Option Bool
  | .atom _ .type | .typedNil _ .type => some true
  | .typedNil _ .paren | .typedNil _ .operation => none
  | .paren _ child => isTypeElem child
  | .operation _ op left right => do
      if ← isTypeElem left then return true
      if !absent right then
        if ← isTypeElem right then return true
      return op == .tilde
  | _ => some false

def isValue : ExprShape → Option Bool
  | .atom _ .value | .typedNil _ .value => some true
  | .typedNil _ .paren | .typedNil _ .operation | .typedNil _ .index => none
  | .operation _ op _ right => some (op != .mul || !absent right)
  | .paren _ child => isValue child
  | .index _ base subscript => do
    if ← isValue base then return true
    isValue subscript
  | _ => some false

theorem unparen_nested (a b id : Nat) (kind : AtomKind) :
    unparen (.paren a (.paren b (.atom id kind))) = some id := rfl

theorem unpackListExpr_original (id : Nat) (storage : Option (List Nat × Nat)) :
    unpackListExpr (.list id storage) = some storage := rfl

theorem isTypeElem_tilde (id : Nat) :
    isTypeElem (.operation id .tilde .absent .absent) = some true := rfl

theorem isValue_star (id : Nat) (left : ExprShape) :
    isValue (.operation id .mul left .absent) = some false := rfl

theorem isValue_index_short (id child nilID : Nat) :
    isValue (.index id (.atom child .value) (.typedNil nilID .index)) = some true := rfl

end GoLean.Compiler.SyntaxExprShape
