namespace GoLean.Compiler.SyntaxPositionMetadata

/-- Go 1.27.0 cmd/compile/internal/syntax/pos.go:14–82, 156–174.
    Pointer identities are represented by indices in a fixture base table. -/
structure Position where
  base : Nat
  line : Nat
  column : Nat

structure PositionBase where
  anchor : Position
  filename : String
  line : Nat
  column : Nat
  trimmed : Bool

def makePos (base line column : Nat) : Position := ⟨base,min line (2^30),min column (2^30)⟩
def posPos (p : Position) : Position := p
def posKnown (p : Position) : Bool := p.line > 0
def posBase (p : Position) : Nat := p.base
def posLine (p : Position) : Nat := p.line
def posCol (p : Position) : Nat := p.column

def fileBase (id : Nat) (name : String) : PositionBase :=
  ⟨makePos id 1 1,name,1,1,false⟩

def lineBase (anchor : Position) (name : String) (trimmed : Bool) (line column : Nat) : PositionBase :=
  ⟨anchor,name,min line (2^30),min column (2^30),trimmed⟩

private def parentFile (bases : List (Option PositionBase)) : Nat → Nat → Nat
  | 0, _ => 0
  | steps + 1, id =>
    match (bases[id]?).join with
    | none => 0
    | some b =>
      if b.anchor.base == id then id else parentFile bases steps b.anchor.base

def posFileBase (p : Position) (bases : List (Option PositionBase)) : Nat :=
  parentFile bases bases.length p.base

def relFilename (b : Option PositionBase) : String := (b.map PositionBase.filename).getD ""

def relLine (p : Position) (b : Option PositionBase) : Nat :=
  match b with
  | none => 0
  | some base => if base.line = 0 then 0 else base.line + p.line - base.anchor.line

def relCol (p : Position) (b : Option PositionBase) : Nat :=
  match b with
  | none => 0
  | some base =>
    if base.column = 0 then 0
    else if p.line == base.anchor.line then base.column + p.column - base.anchor.column
    else p.column

theorem makePos_saturated : (makePos 1 (2^30+1) 3).line = 2^30 := rfl
theorem posPos_identity (p : Position) : posPos p = p := rfl
theorem posKnown_zero (base col : Nat) : posKnown ⟨base,0,col⟩ = false := rfl
theorem posBase_stored (p : Position) : posBase p = p.base := rfl
theorem posLine_stored (p : Position) : posLine p = p.line := rfl
theorem posCol_stored (p : Position) : posCol p = p.column := rfl
theorem fileBase_self (id : Nat) (name : String) : (fileBase id name).anchor.base = id := rfl
theorem lineBase_anchor (p : Position) (name : String) (flag : Bool) (line col : Nat) :
    (lineBase p name flag line col).anchor = p := rfl
theorem posFileBase_nil : posFileBase ⟨0,2,9⟩ [none] = 0 := rfl
theorem relFilename_nil : relFilename none = "" := rfl
theorem relLine_example : relLine ⟨2,8,3⟩ (some (lineBase ⟨1,4,3⟩ "new.go" false 18 2)) = 22 := rfl
theorem relCol_example : relCol ⟨2,4,9⟩ (some (lineBase ⟨1,4,3⟩ "new.go" false 18 2)) = 8 := rfl

end GoLean.Compiler.SyntaxPositionMetadata
