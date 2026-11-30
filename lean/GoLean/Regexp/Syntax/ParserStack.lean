import GoLean.Regexp.Syntax.ParserLeading
import GoLean.Regexp.Syntax.CompileTree
import GoLean.Regexp.Syntax.LexicalHelpers

namespace GoLean.Regexp.Syntax.ParserStack

open TreeMetadata (Node)
open ParserLeading (Parser newRegexp reuse)
open CompileTree (minFoldRune repeatIsValid)

abbrev Bytes := List Nat
abbrev Flags := BitVec 16

structure State where
  pool : Parser
  stack : List Nat
  flags : Flags
  captureCount : Int
  runeCount : Nat
  repeats : Int

def node (s : State) (id : Nat) : Node := s.pool.nodes[id]!.node

def edit (s : State) (id : Nat) (change : Node → Node) : State :=
  { s with pool := { s.pool with
    nodes := s.pool.nodes.modify id fun e => { e with node := change e.node } } }

def allocate (s : State) (op : Nat) : State × Nat :=
  let (pool, id) := newRegexp s.pool op
  ({ s with pool }, id)

def recycled (s : State) (id : Nat) : State := { s with pool := reuse s.pool id }

def appendStack (s : State) (id : Nat) : State := { s with stack := s.stack ++ [id] }

def checkSmall (s : State) (id : Nat) : State :=
  let previous := max 1 s.repeats
  let re := node s id
  let repeatCount := if re.maximum == -1 then re.minimum else re.maximum
  let factor := if re.op == 17 then max 1 repeatCount else 1
  { s with repeats := previous*factor }

/-- Go 1.27.0 regexp/syntax/parse.go:339–365. The final node is kept
separate for repetition or reused for a newly pushed rune. -/
def maybeConcat (s : State) (r : Int) (flags : Flags) : State × Bool :=
  match s.stack.reverse with
  | latest :: prior :: rest =>
    let x := node s latest
    let y := node s prior
    if x.op != 3 || y.op != 3 || x.flags % 2 != y.flags % 2 then (s,false)
    else
      let changed := edit s prior fun n => { n with runes := n.runes ++ x.runes }
      if r ≥ 0 then
        (edit changed latest fun n => { n with runes := [r], flags := flags.toNat }, true)
      else
        (recycled { changed with stack := (prior :: rest).reverse } latest, false)
  | _ => (s,false)

private def foldedPair (a b : Int) : Bool :=
  a ≥ 0 && b ≥ 0 && GoLean.Strings.equalFoldSuccessor a.toNat == b.toNat &&
    GoLean.Strings.equalFoldSuccessor b.toNat == a.toNat

private def compact (n : Node) (flags : Flags) : Option (Int × Flags) :=
  if n.op != 4 then none
  else
    match n.runes with
    | [a,b] => if a == b then some (a, flags &&& 0xfffe)
      else if a+1 == b && foldedPair a b then some (a,flags ||| 1) else none
    | [a,b,c,d] => if a == b && c == d && foldedPair a c then some (a,flags ||| 1) else none
    | _ => none

/-- Go 1.27.0 regexp/syntax/parse.go:293. The parser state is inside the
cheap size and height gates, so no budget panic is possible here. -/
def push (s : State) (id : Nat) : State × Nat :=
  let s := { s with runeCount := s.runeCount + (node s id).runes.length }
  match compact (node s id) s.flags with
  | some (r,flags) =>
    let (changed, combined) := maybeConcat s r flags
    if combined then (changed,0)
    else
      let changed := edit changed id fun n => { n with op := 3, runes := [r], flags := flags.toNat }
      (checkSmall (appendStack changed id) id,id)
  | none =>
    let (changed,_) := maybeConcat s (-1) 0
    (checkSmall (appendStack changed id) id,id)

def literal (s : State) (r : Int) : State :=
  let (s,id) := allocate s 3
  let value := if s.flags.getLsbD 0 then minFoldRune r else r
  (push (edit s id fun n => { n with runes := [value], flags := s.flags.toNat }) id).1

def op (s : State) (operation : Nat) : State × Nat :=
  let (s,id) := allocate s operation
  push (edit s id fun n => { n with flags := s.flags.toNat }) id

abbrev Outcome := Except (String × Bytes) Bytes

private def diagnostic (code : String) (source rest : Bytes) : Outcome :=
  .error (code,source.take (source.length - rest.length))

/-- Go 1.27.0 regexp/syntax/parse.go:404. Tests initialize a small parser
with the suffix lengths expected by its lexical caller. -/
def repeatOp (s : State) (operation : Nat) (minimum maximum : Int)
    (before after lastRepeat : Bytes) : State × Outcome :=
  let perl := s.flags.getLsbD 6
  let nongreedy := perl && after.head? == some 63
  let rest := if nongreedy then after.drop 1 else after
  let flags := if nongreedy then s.flags ^^^ 32 else s.flags
  if perl && !lastRepeat.isEmpty then (s,diagnostic "invalid nested repetition operator" lastRepeat rest)
  else
    match s.stack.getLast? with
    | none => (s,diagnostic "missing argument to repetition operator" before rest)
    | some sub =>
      if (node s sub).op ≥ 128 then (s,diagnostic "missing argument to repetition operator" before rest)
      else
        let (allocated,id) := allocate s operation
        let updated := edit allocated id fun n =>
          { n with flags := flags.toNat, minimum, maximum, children := [Int.ofNat sub] }
        let pool := { updated.pool with nodes := updated.pool.nodes.modify id fun e => { e with freeNext := sub } }
        let shifted := { updated with pool, stack := updated.stack.dropLast ++ [id] }
        let checked := checkSmall shifted id
        let nodes := checked.pool.nodes.map (·.node)
        let invalid := operation == 17 && (minimum ≥ 2 || maximum ≥ 2) &&
          !repeatIsValid nodes id 1000
        (checked,if invalid then diagnostic "invalid repeat count" before rest else .ok rest)

private def invalidUTF8 (suffix : Bytes) : Outcome := .error ("invalid UTF-8",suffix)

private def setBit (flags mask : Flags) (set : Bool) : Flags :=
  if set then flags ||| mask else flags &&& ~~~mask

private def flagsLoop (s : State) (source : Bytes) :
    Nat → Bytes → Flags → Bool → Bool → State × Outcome
  | 0, rest, _, _, _ => (s,diagnostic "invalid or unsupported Perl syntax" source rest)
  | _, [], _, _, _ => (s,diagnostic "invalid or unsupported Perl syntax" source [])
  | fuel+1, input, flags, negative, saw =>
    match nextRune input with
    | .error suffix => (s,invalidUTF8 suffix)
    | .ok (c, rest) =>
      let next := fun mask positive => flagsLoop s source fuel rest (setBit flags mask (positive != negative)) negative true
      match c with
      | 105 => next 1 true
      | 109 => next 16 false
      | 115 => next 8 true
      | 85 => next 32 true
      | 45 =>
        if !negative then flagsLoop s source fuel rest flags true false
        else (s,diagnostic "invalid or unsupported Perl syntax" source rest)
      | 58 | 41 =>
        if negative && !saw then (s,diagnostic "invalid or unsupported Perl syntax" source rest)
        else
          let next := if c == 58 then (op s 128).1 else s
          ({ next with flags }, .ok rest)
      | _ => (s,diagnostic "invalid or unsupported Perl syntax" source rest)

/-- Go 1.27.0 regexp/syntax/parse.go:1141. The source begins with "(?". -/
def parsePerlFlags (s : State) (input : Bytes) : State × Outcome :=
  let namedP := input.length > 4 && (input.drop 2).take 2 == [80,60]
  let named := input.length > 3 && input[2]? == some 60
  if namedP || named then
    match input.idxOf? 62 with
    | none =>
      match checkUTF8 input with
      | some suffix => (s,invalidUTF8 suffix)
      | none => (s,.error ("invalid named capture",input))
    | some last =>
      let start := if named then 3 else 4
      let name := (input.take last).drop start
      match checkUTF8 name with
      | some suffix => (s,invalidUTF8 suffix)
      | none =>
        if !isValidCaptureName name then (s,.error ("invalid named capture",input.take (last+1)))
        else
          let updated := { s with captureCount := s.captureCount+1 }
          let (updated,id) := op updated 128
          let named := edit updated id fun n => { n with capture := updated.captureCount, name }
          (named,.ok (input.drop (last+1)))
  else flagsLoop s input input.length (input.drop 2) s.flags false false

theorem maybeConcat_empty (s : State) (r : Int) (flags : Flags) (empty : s.stack = []) :
    maybeConcat s r flags = (s,false) := by simp [maybeConcat,empty]

theorem push_countsRunes (s : State) (id : Nat)
    (plain : compact (node s id) s.flags = none)
    (noPrev : s.stack = []) :
    (push s id).1.runeCount = s.runeCount + (node s id).runes.length := by
  simp only [push, node] at *
  rw [plain]
  simp [maybeConcat, noPrev, checkSmall, appendStack]

theorem literal_isPush (s : State) (r : Int) :
    literal s r =
      let (s,id) := allocate s 3
      let value := if s.flags.getLsbD 0 then minFoldRune r else r
      (push (edit s id fun n => { n with runes := [value], flags := s.flags.toNat }) id).1 := rfl

theorem op_isPush (s : State) (operation : Nat) :
    op s operation =
      let (s,id) := allocate s operation
      push (edit s id fun n => { n with flags := s.flags.toNat }) id := rfl

theorem repeat_empty (s : State) (operation : Nat) (m n : Int) (before : Bytes)
    (empty : s.stack = []) :
    repeatOp s operation m n before [] [] = (s,.error ("missing argument to repetition operator",before)) := by
  simp [repeatOp, empty, diagnostic]

theorem parsePerlFlags_emptyPrefix (s : State) :
    parsePerlFlags s [40,63] = (s,.error ("invalid or unsupported Perl syntax",[40,63])) := rfl

end GoLean.Regexp.Syntax.ParserStack
