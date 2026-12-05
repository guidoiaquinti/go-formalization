import Init.Omega

namespace GoLean.Go.Types.CheckerAccess

inductive MemberKind where
  | field (type : Nat) (embed : Option (Nat × Bool))
  | method (pointerReceiver : Bool) (arguments : List Nat) (result : Nat)
  deriving DecidableEq, Repr

structure Member where
  name : Nat
  object : Nat
  index : Nat
  kind : MemberKind
  deriving DecidableEq, Repr

structure NamedStruct where
  type : Nat
  members : List Member
  deriving DecidableEq, Repr

structure PackageConstant where
  name : Nat
  object : Nat
  type : Nat
  value : Int
  deriving DecidableEq, Repr

inductive Receiver where
  | structureValue (type : Nat) (pointer addressable : Bool)
  | structureType (type : Nat) (pointer : Bool)
  | package (constants : List PackageConstant)

structure SearchNode where
  type : Nat
  path : List Nat
  indirect : Bool

private def membersOf (types : List NamedStruct) (id : Nat) : List Member :=
  ((types.find? fun t => t.type == id).map NamedStruct.members).getD []

private def findMatches (types : List NamedStruct) (name : Nat) (node : SearchNode) :
    List (SearchNode × Member) :=
  ((membersOf types node.type).filter fun m => m.name == name).map fun m => (node, m)

private def nextLayer (types : List NamedStruct) (node : SearchNode) : List SearchNode :=
  (membersOf types node.type).filterMap fun m =>
    match m.kind with
    | .field _ (some (type, pointer)) =>
      some ⟨type, node.path ++ [m.index], pointer || node.indirect⟩
    | _ => none

private inductive Lookup where
  | absent
  | ambiguous
  | found (node : SearchNode) (member : Member)

private def lookup (types : List NamedStruct) (name : Nat) : Nat → List SearchNode → Lookup
  | 0, _ | _, [] => .absent
  | fuel + 1, nodes =>
    match nodes.flatMap (findMatches types name) with
    | [] => lookup types name fuel (nodes.flatMap (nextLayer types))
    | [(node, m)] => .found node m
    | _ => .ambiguous

inductive Selection where
  | field (object type : Nat) (path : List Nat) (indirect addressable : Bool)
  | method (object : Nat) (path : List Nat) (indirect expression : Bool)
      (arguments : List Nat) (result : Nat)
  | constant (object type : Nat) (value : Int)
  | failure (category : String) (position : Nat)
  deriving DecidableEq, Repr

private def selectMember (types : List NamedStruct) (name root : Nat)
    (pointer addressable typeExpr : Bool) (basePos selPos : Nat) : Selection :=
  match lookup types name (types.length + 1) [⟨root, [], pointer⟩] with
  | .absent => .failure "missing" selPos
  | .ambiguous => .failure "ambiguous" selPos
  | .found node member =>
    let path := node.path ++ [member.index]
    match member.kind with
    | .field type _ =>
      if typeExpr then .failure "field-on-type" basePos
      else .field member.object type path node.indirect (addressable || node.indirect)
    | .method ptr args ret =>
      if ptr && !(node.indirect || addressable) then .failure "pointer" selPos
      else
        let actualArgs := if typeExpr then (if pointer then root + 100 else root) :: args else args
        .method member.object path node.indirect typeExpr actualArgs ret

/-- Go 1.27.0, go/types/call.go:686–973 and lookup.go:147–282.
Local named struct layouts form an acyclic graph. Each level preserves all
paths so a same-level duplicate does not get mistaken for a unique promotion.
Pointer type IDs in method-expression parameters use the base ID plus 100. -/
def checkerSelector (types : List NamedStruct) (receiver : Receiver)
    (name basePos selPos : Nat) : Selection :=
  match receiver with
  | .structureValue root pointer addr => selectMember types name root pointer addr false basePos selPos
  | .structureType root pointer => selectMember types name root pointer false true basePos selPos
  | .package constants =>
    match constants.find? (fun c => c.name == name) with
    | some c => .constant c.object c.type c.value
    | none => .failure "import" selPos

theorem checkerSelector_direct_field (types : List NamedStruct) (members : List Member)
    (root name obj fieldType index basePos selPos : Nat) (addressable pointer : Bool)
    (present : types.find? (fun t => t.type == root) = some ⟨root, members⟩)
    (unique : members.filter (fun m => m.name == name) =
      [⟨name, obj, index, .field fieldType none⟩]) :
    checkerSelector types (.structureValue root pointer addressable) name basePos selPos =
      .field obj fieldType [index] pointer (addressable || pointer) := by
  simp [checkerSelector, selectMember, lookup, findMatches, membersOf, present, unique]

theorem checkerSelector_promoted_field (types : List NamedStruct) (childMembers : List Member)
    (root child embedName fieldName embedObj fieldObj fieldType ei fi basePos selPos : Nat)
    (pointer : Bool) (differentNames : embedName ≠ fieldName)
    (embed : types.find? (fun t => t.type == root) =
      some ⟨root, [⟨embedName, embedObj, ei, .field child (some (child, pointer))⟩]⟩)
    (target : types.find? (fun t => t.type == child) = some ⟨child, childMembers⟩)
    (unique : childMembers.filter (fun m => m.name == fieldName) =
      [⟨fieldName, fieldObj, fi, .field fieldType none⟩]) :
    checkerSelector types (.structureValue root false true) fieldName basePos selPos =
      .field fieldObj fieldType [ei, fi] pointer true := by
  cases types with
  | nil => simp at embed
  | cons hd tail =>
    simp [checkerSelector, selectMember, lookup, findMatches, membersOf, nextLayer,
      embed, target, unique, differentNames]

theorem checkerSelector_ambiguous (types : List NamedStruct) (leftMembers rightMembers : List Member)
    (root left right name basePos selPos : Nat) (leftEmbed rightEmbed : Member)
    (leftMatch rightMatch : Member) (lt rt : Nat) (lp rp : Bool)
    (leftField : leftEmbed.kind = .field lt (some (left, lp)))
    (rightField : rightEmbed.kind = .field rt (some (right, rp)))
    (leftDifferent : leftEmbed.name ≠ name) (rightDifferent : rightEmbed.name ≠ name)
    (direct : types.find? (fun t => t.type == root) = some ⟨root, [leftEmbed, rightEmbed]⟩)
    (leftPresent : types.find? (fun t => t.type == left) = some ⟨left, leftMembers⟩)
    (rightPresent : types.find? (fun t => t.type == right) = some ⟨right, rightMembers⟩)
    (leftUnique : leftMembers.filter (fun m => m.name == name) = [leftMatch])
    (rightUnique : rightMembers.filter (fun m => m.name == name) = [rightMatch]) :
    checkerSelector types (.structureValue root false true) name basePos selPos =
      .failure "ambiguous" selPos := by
  cases types with
  | nil => simp at direct
  | cons hd tail =>
    simp [checkerSelector, selectMember, lookup, findMatches, membersOf, nextLayer, direct,
      leftField, rightField, leftDifferent, rightDifferent, leftPresent, rightPresent, leftUnique, rightUnique]

theorem checkerSelector_method_expression (types : List NamedStruct) (members : List Member)
    (root name obj index basePos selPos ret : Nat) (args : List Nat) (pointerReceiver : Bool)
    (present : types.find? (fun t => t.type == root) = some ⟨root, members⟩)
    (unique : members.filter (fun m => m.name == name) =
      [⟨name, obj, index, .method pointerReceiver args ret⟩]) :
    checkerSelector types (.structureType root false) name basePos selPos =
      if pointerReceiver then .failure "pointer" selPos
      else .method obj [index] false true (root :: args) ret := by
  simp [checkerSelector, selectMember, lookup, findMatches, membersOf, present, unique]

theorem checkerSelector_import_constant (types : List NamedStruct) (rest : List PackageConstant)
    (name obj typ basePos selPos : Nat) (value : Int) :
    checkerSelector types (.package (⟨name, obj, typ, value⟩ :: rest)) name basePos selPos =
      .constant obj typ value := by
  simp [checkerSelector]

theorem checkerSelector_import_missing (types : List NamedStruct) (constants : List PackageConstant)
    (name basePos selPos : Nat) (absent : constants.find? (fun c => c.name == name) = none) :
    checkerSelector types (.package constants) name basePos selPos = .failure "import" selPos := by
  simp [checkerSelector, absent]

inductive IndexedBase where
  | array (element : Nat) (length : Int) (addressable : Bool)
  | arrayPointer (element : Nat) (length : Int)
  | slice (element : Nat)
  | string (staticLength : Option Int)
  | map (key element : Nat)
  | other

inductive Key where
  | integer (value : Int)
  | dynamicInteger (type : Nat)
  | fractional
  | text
  | boolean

inductive IndexMode where
  | variable
  | value
  | mapEntry
  deriving DecidableEq, Repr

structure IndexResult where
  result : Option (IndexMode × Nat)
  diagnostic : Option (String × Nat)
  deriving DecidableEq, Repr

private def ordinaryIndex (mode : IndexMode) (element : Nat) (limit : Option Int)
    (key : Key) (pos : Nat) : IndexResult :=
  let diagnostic :=
    match key with
    | .integer n =>
      if n < 0 then some ("negative", pos)
      else if limit.any (fun m => n ≥ m) then some ("bounds", pos)
      else none
    | .dynamicInteger _ => none
    | .fractional => some ("fraction", pos)
    | _ => some ("conversion", pos)
  ⟨some (mode, element), diagnostic⟩

private def mapKeyError (target : Nat) (key : Key) (position : Nat) : Option (String × Nat) :=
  -- IDs 1, 2, 3 and 4 denote int, bool, string and byte in the bridge.
  match key with
  | .integer n =>
    if target == 1 then none
    else if target == 4 then
      if n < 0 ∨ n ≥ 256 then some ("overflow", position) else none
    else some ("key", position)
  | .dynamicInteger type => if type == target then none else some ("key", position)
  | .fractional => some (if target == 1 || target == 4 then "fraction" else "key", position)
  | .text => if target == 3 then none else some ("key", position)
  | .boolean => if target == 2 then none else some ("key", position)

/-- Go 1.27.0, go/types/index.go:19–227 and 420–479. Ordinary, nongeneric
index operands are classified after evaluating the base. Integer values
other than explicitly narrowed map keys fit the target int. -/
def checkerIndexExpr (base : IndexedBase) (key : Key) (operandPos indexPos : Nat) : IndexResult :=
  match base with
  | .array elem len addr => ordinaryIndex (if addr then .variable else .value) elem (some len) key indexPos
  | .arrayPointer elem len => ordinaryIndex .variable elem (some len) key indexPos
  | .slice elem => ordinaryIndex .variable elem none key indexPos
  | .string limit => ordinaryIndex .value 4 limit key indexPos
  | .map target value => ⟨some (.mapEntry, value), mapKeyError target key indexPos⟩
  | .other => ⟨none, some ("nonindexable", operandPos)⟩

theorem checkerIndexExpr_array_valid (element : Nat) (size index : Int) (p q : Nat)
    (addr : Bool) (lo : index ≥ 0) (hi : index < size) :
    checkerIndexExpr (.array element size addr) (.integer index) p q =
      ⟨some (if addr then .variable else .value, element), none⟩ := by
  simp [checkerIndexExpr, ordinaryIndex, show ¬index < 0 by omega, show ¬index ≥ size by omega]

theorem checkerIndexExpr_pointer_bound (element : Nat) (size index : Int) (p q : Nat)
    (lo : index ≥ 0) (hi : index ≥ size) :
    checkerIndexExpr (.arrayPointer element size) (.integer index) p q =
      ⟨some (.variable, element), some ("bounds", q)⟩ := by
  simp [checkerIndexExpr, ordinaryIndex, show ¬index < 0 by omega, hi]

theorem checkerIndexExpr_string_bytes (length : Option Int) (p q type : Nat) :
    checkerIndexExpr (.string length) (.dynamicInteger type) p q = ⟨some (.value, 4), none⟩ := by
  simp [checkerIndexExpr, ordinaryIndex]

theorem checkerIndexExpr_map_key (keyType element key p q : Nat) :
    checkerIndexExpr (.map keyType element) (.dynamicInteger key) p q =
      ⟨some (.mapEntry, element), if key == keyType then none else some ("key", q)⟩ := by
  simp [checkerIndexExpr, mapKeyError]

theorem checkerIndexExpr_map_constant_keys (element : Nat) (n : Int) (p q : Nat)
    (byteRange : 0 ≤ n ∧ n < 256) :
    checkerIndexExpr (.map 4 element) (.integer n) p q =
      ⟨some (.mapEntry, element), none⟩ ∧
    checkerIndexExpr (.map 3 element) .text p q =
      ⟨some (.mapEntry, element), none⟩ ∧
    checkerIndexExpr (.map 2 element) .boolean p q =
      ⟨some (.mapEntry, element), none⟩ ∧
    checkerIndexExpr (.map 3 element) .boolean p q =
      ⟨some (.mapEntry, element), some ("key", q)⟩ := by
  simp [checkerIndexExpr, mapKeyError, show ¬ (n < 0 ∨ n ≥ 256) by omega]

theorem checkerIndexExpr_map_byte_overflow (element : Nat) (n : Int) (p q : Nat)
    (outside : n < 0 ∨ n ≥ 256) :
    checkerIndexExpr (.map 4 element) (.integer n) p q =
      ⟨some (.mapEntry, element), some ("overflow", q)⟩ := by
  simp [checkerIndexExpr, mapKeyError, outside]

theorem checkerIndexExpr_nonindexable (key : Key) (p q : Nat) :
    checkerIndexExpr .other key p q = ⟨none, some ("nonindexable", p)⟩ := by
  rfl

theorem checkerIndexExpr_slice_negative (element : Nat) (index : Int) (p q : Nat) (neg : index < 0) :
    checkerIndexExpr (.slice element) (.integer index) p q =
      ⟨some (.variable, element), some ("negative", q)⟩ := by
  simp [checkerIndexExpr, ordinaryIndex, neg]

end GoLean.Go.Types.CheckerAccess
