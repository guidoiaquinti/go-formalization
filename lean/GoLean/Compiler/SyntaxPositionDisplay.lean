import GoLean.Compiler.SyntaxPositionMetadata

namespace GoLean.Compiler.SyntaxPositionDisplay

open GoLean.Compiler.SyntaxPositionMetadata

/-- Pinned Go 1.27.0 cmd/compile/internal/syntax/pos.go:216–221. -/
def sat32 (value : Nat) : Nat := min value (2^30)

def newTrimmedFileBase (id : Nat) (name : String) (trimmed : Bool) : PositionBase :=
  { fileBase id name with trimmed := trimmed }

def baseIsFile (id : Nat) (b : Option PositionBase) : Bool :=
  (b.map fun x => x.anchor.base == id).getD false

def basePos (b : Option PositionBase) : Position := (b.map PositionBase.anchor).getD ⟨0,0,0⟩
def baseFilename (b : Option PositionBase) : String := (b.map PositionBase.filename).getD ""
def baseLine (b : Option PositionBase) : Nat := (b.map PositionBase.line).getD 0
def baseCol (b : Option PositionBase) : Nat := (b.map PositionBase.column).getD 0
def baseTrimmed (b : Option PositionBase) : Bool := (b.map PositionBase.trimmed).getD false

structure Rendering where
  filename : String
  line : Nat
  column : Nat
  deriving BEq

def renderPosition (x : Rendering) : String :=
  if x.line = 0 then if x.filename.isEmpty then "<unknown position>" else x.filename
  else if x.column = 0 then s!"{x.filename}:{x.line}"
  else s!"{x.filename}:{x.line}:{x.column}"

private def atBase (bases : List (Option PositionBase)) (id : Nat) : Option PositionBase :=
  (bases[id]?).join

def positionString (p : Position) (bases : List (Option PositionBase)) : String :=
  let b := atBase bases p.base
  let rel : Rendering := ⟨relFilename b,relLine p b,relCol p b⟩
  let abs : Rendering := ⟨relFilename (atBase bases (basePos b).base),p.line,p.column⟩
  renderPosition rel ++ (if rel == abs then "" else "[" ++ renderPosition abs ++ "]")

private def orderSign : Ordering → Int | .lt => -1 | .eq => 0 | .gt => 1

def positionCmp (p q : Position) (bases : List (Option PositionBase)) : Int :=
  orderSign ((compare (relFilename (atBase bases p.base)) (relFilename (atBase bases q.base))).then
    ((compare p.line q.line).then (compare p.column q.column)))

theorem sat32_boundary : sat32 (2^30+1) = 2^30 ∧ sat32 (2^30-1) = 2^30-1 := ⟨rfl,rfl⟩
theorem newTrimmedFileBase_flag (id : Nat) (name : String) (v : Bool) :
    (newTrimmedFileBase id name v).trimmed = v := rfl
theorem baseIsFile_nil (id : Nat) : baseIsFile id none = false := rfl
theorem basePos_nil : (basePos none).line = 0 := rfl
theorem baseFilename_nil : baseFilename none = "" := rfl
theorem baseLine_nil : baseLine none = 0 := rfl
theorem baseCol_nil : baseCol none = 0 := rfl
theorem baseTrimmed_nil : baseTrimmed none = false := rfl
theorem renderPosition_unknown : renderPosition ⟨"",0,5⟩ = "<unknown position>" := rfl
theorem positionString_unknown : positionString ⟨0,0,0⟩ [none] = "<unknown position>" := rfl
theorem positionCmp_columns : positionCmp ⟨0,1,4⟩ ⟨0,1,5⟩ [none] = -1 := rfl

end GoLean.Compiler.SyntaxPositionDisplay
