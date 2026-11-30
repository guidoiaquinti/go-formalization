import GoLean.Regexp.Syntax.CompilerPrimitives
import GoLean.Regexp.Syntax.TreeMetadata

namespace GoLean.Regexp.Syntax.CompileTree

open CompilerPrimitives
open TreeMetadata (Node)

private def simpleFold (r : Int) : Int :=
  if r < 0 then r else Int.ofNat (GoLean.Strings.equalFoldSuccessor r.toNat)

private def minimumFold (start : Int) : Nat → Int → Int → Int
  | 0, _, smallest => smallest
  | fuel + 1, r, smallest =>
    if r == start then smallest else minimumFold start fuel (simpleFold r) (min smallest r)

/-- Go 1.27.0 regexp/syntax/parse.go:380–391, 2014–2015.
The pinned Unicode 17 fold cycles have at most four members. -/
def minFoldRune (r : Int) : Int :=
  if r < 0x41 || r > 0x1e943 then r else minimumFold r 4 (simpleFold r) r

/-- Go 1.27.0 regexp/syntax/compile.go:272–298. Rune slices are observed by value. -/
def compileRune (p : Program) (runes : List Int) (flags : Nat) : Update Fragment :=
  let fold := match runes with
    | [r] => flags.testBit 0 && simpleFold r != r
    | _ => false
  let opcode := match runes with
    | [_] => if fold then 7 else 8
    | [a,b] => if a == b then 8 else if a == 0 && b == 0x10ffff then 9 else 7
    | [0,9,11,0x10ffff] => 10
    | _ => 7
  let added := addInst p opcode
  let index := added.value.index
  let inst := ⟨opcode, 0, if fold then 1 else 0, runes.toArray⟩
  ⟨⟨index, makePatchList (index * 2), false⟩,
    { added.program with instructions := added.program.instructions.set! index inst }, ""⟩

private def checked (r : Update Fragment) : Except String (Update Fragment) :=
  if r.failure.isEmpty then .ok r else .error r.failure

private def nodeAt (nodes : Array Node) (index : Int) : Except String Node :=
  if index < 0 then .error "nil receiver" else
    match nodes[index.toNat]? with
    | some node => .ok node
    | none => .error "nil receiver"

private def word32 (n : Int) : Nat := (n % (2^32 : Int)).toNat

private def compileAt (nodes : Array Node) (width : Nat) :
    Nat → Program → Int → Except String (Update Fragment)
  | 0, _, _ => .error "nonterminating walk"
  | fuel + 1, p, index => do
    let node ← nodeAt nodes index
    let enter (p : Program) :=
      match node.children.head? with
      | some child => compileAt nodes width fuel p child
      | none => .error "bounds"
    let lazy := node.flags.testBit 5
    match node.op with
    | 1 => return ⟨fail p, p, ""⟩
    | 2 => return nop p
    | 3 => match node.runes with
      | [] => return nop p
      | r :: rest =>
        rest.foldlM (fun prior next =>
          let tail := compileRune prior.program [next] node.flags
          checked (concat tail.program prior.value tail.value)) (compileRune p [r] node.flags)
    | 4 => return compileRune p node.runes node.flags
    | 5 => return compileRune p [0,9,11,0x10ffff] 0
    | 6 => return compileRune p [0,0x10ffff] 0
    | 7 | 8 | 9 | 10 | 11 | 12 => return emptyWidth p (2^(node.op - 7))
    | 13 =>
      let bra := capture p width (word32 (2 * node.capture))
      let body ← enter bra.program
      let ket := capture body.program width (word32 (2 * node.capture + 1))
      let joined ← checked (concat ket.program bra.value body.value)
      checked (concat joined.program joined.value ket.value)
    | 14 => let body ← enter p; checked (star body.program body.value lazy)
    | 15 => let body ← enter p; checked (plus body.program body.value lazy)
    | 16 => let body ← enter p; checked (quest body.program body.value lazy)
    | 18 => match node.children with
      | [] => return nop p
      | first :: rest =>
        let head ← compileAt nodes width fuel p first
        rest.foldlM (fun prior child => do
          let tail ← compileAt nodes width fuel prior.program child
          checked (concat tail.program prior.value tail.value)) head
    | 19 =>
      node.children.foldlM (fun prior child => do
        let tail ← compileAt nodes width fuel prior.program child
        checked (alternate tail.program prior.value tail.value)) ⟨{}, p, ""⟩
    | _ => .error "regexp: unhandled case in compile"

/-- Go 1.27.0 regexp/syntax/compile.go:89–151. The fixture is a bounded tree. -/
def compileFragment (nodes : Array Node) (width : Nat) (p : Program) (root : Int) :
    Except String (Update Fragment) := compileAt nodes width (nodes.size + 1) p root

/-- Go 1.27.0 regexp/syntax/compile.go:71–78. -/
def compile (nodes : Array Node) (width : Nat) (root : Int) : Except String Program := do
  let body ← compileFragment nodes width init root
  let matched := addInst body.program 4
  let patched := patch matched.program body.value.exits matched.value.index
  if patched.failure.isEmpty then return { patched.program with start := Int.ofNat body.value.index }
  else .error patched.failure

private def repeatAt (nodes : Array Node) : Nat → Int → Int → Bool
  | 0, _, _ => false
  | fuel + 1, index, budget =>
    match nodeAt nodes index with
    | .error _ => false
    | .ok node =>
      let m := if node.maximum < 0 then node.minimum else node.maximum
      let counted := node.op == 17
      if counted && node.maximum == 0 then true
      else if counted && m > budget then false
      else
        let next := if counted && m > 0 then budget / m else budget
        node.children.all fun child => repeatAt nodes fuel child next

/-- Go 1.27.0 regexp/syntax/parse.go:452–474. -/
def repeatIsValid (nodes : Array Node) (root budget : Int) : Bool :=
  repeatAt nodes (nodes.size + 1) root budget

theorem minFoldRune_below (r : Int) (h : r < 0x41) : minFoldRune r = r := by
  simp [minFoldRune, h]

theorem compileRune_any (flags : Nat) :
    ((compileRune init [0, 0x10ffff] flags).program.instructions.back?).map (·.op) =
      some 9 := rfl

theorem compileFragment_empty (width : Nat) :
    compileFragment #[{ op := 2 }] width init 0 = .ok (nop init) := rfl

theorem compile_noMatch (width : Nat) :
    (compile #[{ op := 1 }] width 0).map (fun p =>
      (p.start, p.instructions.toList.map (·.op))) = .ok (0, [5, 4]) := rfl

theorem repeatIsValid_zero (child : Node) (budget : Int) :
    repeatIsValid #[{ op := 17, children := [1], maximum := 0 }, child] 0 budget = true := rfl

end GoLean.Regexp.Syntax.CompileTree
