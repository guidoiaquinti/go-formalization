namespace GoLean.Compiler.TypeProperties

inductive Marker where
  | ordinary | memory | flags | void | untypedString | untypedBool
  deriving BEq

structure TypeView where
  kind : Nat
  identity : Marker := .ordinary
  tupleSecond : Marker := .ordinary
  results : List Marker := []
  simd : Bool := false

def isMemory (t : TypeView) : Bool :=
  t.identity == .memory || (t.kind == 35 && t.tupleSecond == .memory) ||
    (t.kind == 36 && t.results.getLast? == some .memory)

def isFlags (t : TypeView) : Bool := t.identity == .flags
def isVoid (t : TypeView) : Bool := t.identity == .void
def isTuple (t : TypeView) : Bool := t.kind == 35
def isResults (t : TypeView) : Bool := t.kind == 36
def isSIMD (t : TypeView) : Bool := t.simd
def isPtrShaped (t : TypeView) : Bool := [17, 18, 22, 23, 28].contains t.kind

def isUntyped (t : Option TypeView) : Bool :=
  t.any fun t => t.identity == .untypedString || t.identity == .untypedBool ||
    t.kind == 29 || t.kind == 30

theorem isMemory_last :
    isMemory ⟨36,.ordinary,.ordinary,[.memory,.flags],false⟩ = false ∧
    isMemory ⟨36,.ordinary,.ordinary,[.flags,.memory],false⟩ = true := ⟨rfl,rfl⟩
theorem isFlags_identity : isFlags ⟨34,.flags,.ordinary,[],false⟩ = true := rfl
theorem isVoid_identity : isVoid ⟨34,.void,.ordinary,[],false⟩ = true := rfl
theorem isTuple_kind : isTuple ⟨35,.ordinary,.ordinary,[],false⟩ = true := rfl
theorem isResults_empty : isResults ⟨36,.ordinary,.ordinary,[],false⟩ = true := rfl
theorem isSIMD_flag (t : TypeView) : isSIMD t = t.simd := rfl
theorem isPtrShaped_function : isPtrShaped ⟨18,.ordinary,.ordinary,[],false⟩ = true := rfl
theorem isUntyped_nil : isUntyped none = false := rfl

end GoLean.Compiler.TypeProperties
