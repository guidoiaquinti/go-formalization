import GoLean.Regexp.Syntax.ProgramWalk

namespace GoLean.Regexp.Syntax.CompilerPrimitives

open ProgramWalk (Inst)

structure LinkList where
  head : Nat := 0
  tail : Nat := 0
deriving Inhabited, Repr, DecidableEq

def makePatchList (link : Nat) : LinkList := ⟨link, link⟩

structure Fragment where
  index : Nat := 0
  exits : LinkList := {}
  nullable : Bool := false
deriving Inhabited, Repr, DecidableEq

structure Program where
  instructions : Array Inst
  start : Int := 0
  numCap : Int := 0

structure Update (α : Type) where
  value : α
  program : Program
  failure : String := ""

private def readLink (inst : Inst) (link : Nat) : Nat :=
  if link % 2 == 0 then inst.out else inst.arg

private def writeLink (inst : Inst) (link value : Nat) : Inst :=
  if link % 2 == 0 then { inst with out := value } else { inst with arg := value }

private def setLink (p : Program) (link value : Nat) : Program :=
  let position := link / 2
  let updated := writeLink (p.instructions[position]!) link value
  { p with instructions := p.instructions.set! position updated }

private def patchWalk (value : Nat) : Nat → Nat → Program → Update Unit
  | 0, _, p => ⟨(), p, "nonterminating links"⟩
  | fuel + 1, link, p =>
    if link == 0 then ⟨(), p, ""⟩
    else match p.instructions[link / 2]? with
      | none => ⟨(), p, "bounds"⟩
      | some i => patchWalk value fuel (readLink i link) (setLink p link value)

def patch (p : Program) (list : LinkList) (value : Nat) : Update Unit :=
  patchWalk value (p.instructions.size * 2 + 2) list.head p

def append (p : Program) (left right : LinkList) : Update LinkList :=
  if left.head == 0 then ⟨right, p, ""⟩
  else if right.head == 0 then ⟨left, p, ""⟩
  else if left.tail / 2 >= p.instructions.size then ⟨{}, p, "bounds"⟩
  else ⟨⟨left.head, right.tail⟩, setLink p left.tail right.head, ""⟩

def addInst (p : Program) (opcode : Nat) : Update Fragment :=
  let fragment : Fragment := ⟨p.instructions.size % 2^32, {}, true⟩
  ⟨fragment, { p with instructions := p.instructions.push ⟨opcode,0,0,#[]⟩ }, ""⟩

def init : Program := ⟨#[⟨5,0,0,#[]⟩], 0, 2⟩

def nop (p : Program) : Update Fragment :=
  let added := addInst p 6
  { added with value := { added.value with exits := makePatchList (2 * added.value.index % 2^32) } }

def fail (_ : Program) : Fragment := {}

private def incrementSigned (width arg : Nat) : Int :=
  let v := (arg + 1) % 2 ^ width
  if v >= 2 ^ (width - 1) then Int.ofNat v - Int.ofNat (2 ^ width) else Int.ofNat v

def capture (p : Program) (wordBits arg : Nat) : Update Fragment :=
  let added := addInst p 2
  let index := added.value.index
  let program := setLink added.program (2 * index + 1) arg
  let program := { program with numCap := max p.numCap (incrementSigned wordBits arg) }
  ⟨{ added.value with exits := makePatchList (2 * index % 2^32) }, program, ""⟩

/-- Go 1.27.0 regexp/syntax/compile.go:189–199. -/
def concat (p : Program) (left right : Fragment) : Update Fragment :=
  if left.index == 0 || right.index == 0 then ⟨{}, p, ""⟩
  else
    let patched := patch p left.exits right.index
    ⟨⟨left.index, right.exits, left.nullable && right.nullable⟩, patched.program, patched.failure⟩

/-- Go 1.27.0 regexp/syntax/compile.go:201–217. -/
def alternate (p : Program) (left right : Fragment) : Update Fragment :=
  if left.index == 0 then ⟨right, p, ""⟩
  else if right.index == 0 then ⟨left, p, ""⟩
  else
    let added := addInst p 0
    let index := added.value.index
    let p := setLink (setLink added.program (2 * index) left.index) (2 * index + 1) right.index
    let joined := append p left.exits right.exits
    ⟨⟨index, joined.value, left.nullable || right.nullable⟩, joined.program, joined.failure⟩

private def fork (p : Program) (body : Fragment) (nongreedy : Bool) : Update Fragment :=
  let added := addInst p 0
  let index := added.value.index
  let entryField := 2 * index + if nongreedy then 1 else 0
  let exitField := 2 * index + if nongreedy then 0 else 1
  ⟨⟨index, makePatchList exitField, true⟩, setLink added.program entryField body.index, ""⟩

/-- Go 1.27.0 regexp/syntax/compile.go:219–232. -/
def quest (p : Program) (body : Fragment) (nongreedy : Bool) : Update Fragment :=
  let branched := fork p body nongreedy
  let joined := append branched.program branched.value.exits body.exits
  ⟨{ branched.value with exits := joined.value }, joined.program, joined.failure⟩

/-- Go 1.27.0 regexp/syntax/compile.go:238–250. -/
def loop (p : Program) (body : Fragment) (nongreedy : Bool) : Update Fragment :=
  let branched := fork p body nongreedy
  let patched := patch branched.program body.exits branched.value.index
  ⟨branched.value, patched.program, patched.failure⟩

/-- Go 1.27.0 regexp/syntax/compile.go:261–263. -/
def plus (p : Program) (body : Fragment) (nongreedy : Bool) : Update Fragment :=
  let cycled := loop p body nongreedy
  { cycled with value := { body with exits := cycled.value.exits } }

/-- Go 1.27.0 regexp/syntax/compile.go:252–259. -/
def star (p : Program) (body : Fragment) (nongreedy : Bool) : Update Fragment :=
  if body.nullable then
    let repeated := plus p body nongreedy
    if repeated.failure.isEmpty then quest repeated.program repeated.value nongreedy else repeated
  else loop p body nongreedy

/-- Go 1.27.0 regexp/syntax/compile.go:265–270. -/
def emptyWidth (p : Program) (op : Nat) : Update Fragment :=
  let added := addInst p 3
  let index := added.value.index
  ⟨{ added.value with exits := makePatchList (2 * index) }, setLink added.program (2 * index + 1) op, ""⟩

theorem concat_fail (p : Program) (right : Fragment) :
    (concat p {} right).program = p := rfl

theorem alternate_fail (p : Program) (right : Fragment) :
    (alternate p {} right).value = right := rfl

theorem quest_nullable (p : Program) (body : Fragment) (nongreedy : Bool) :
    (quest p body nongreedy).value.nullable = true := rfl

theorem loop_nullable (p : Program) (body : Fragment) (nongreedy : Bool) :
    (loop p body nongreedy).value.nullable = true := rfl

theorem plus_index (p : Program) (body : Fragment) (nongreedy : Bool) :
    (plus p body nongreedy).value.index = body.index := rfl

theorem star_nonnullable (p : Program) (body : Fragment) (nongreedy : Bool)
    (h : body.nullable = false) : star p body nongreedy = loop p body nongreedy := by
  simp [star, h]

theorem emptyWidth_nullable (p : Program) (op : Nat) :
    (emptyWidth p op).value.nullable = true := rfl

theorem makePatchList_equal (link : Nat) :
    (makePatchList link).head = (makePatchList link).tail := rfl

theorem patch_empty (p : Program) (v : Nat) :
    (patch p ⟨0,1⟩ v).program = p := rfl

theorem append_empty (p : Program) (right : LinkList) :
    (append p ⟨0,0⟩ right).value = right := rfl

theorem addInst_nullable (p : Program) (op : Nat) : (addInst p op).value.nullable = true := rfl

theorem init_implicitCaptures : init.numCap = 2 := rfl

theorem nop_index (p : Program) : (nop p).value.exits.head = 2 * (p.instructions.size % 2^32) % 2^32 := rfl

theorem fail_notNullable (p : Program) : (fail p).nullable = false := rfl

theorem capture_capMaximum (p : Program) (width arg : Nat) :
    (capture p width arg).program.numCap = max p.numCap (incrementSigned width arg) := rfl

end GoLean.Regexp.Syntax.CompilerPrimitives
