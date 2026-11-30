import GoLean.Regexp.Syntax.ParserStack
import GoLean.Regexp.Syntax.AlternationClasses

namespace GoLean.Regexp.Syntax.ParserComposite

open ParserStack
open TreeMetadata (Node)

private def ranged (n : Node) : AlternationClasses.Expression :=
  ⟨n.op,n.flags,n.runes.map Int.toNat⟩

private def changeClass (s : State) (id : Nat) (classValue : AlternationClasses.Expression) : State :=
  edit s id fun n => { n with op := classValue.op, runes := classValue.runes.map Int.ofNat }

private def cleaned (s : State) (id : Nat) : State :=
  let n := node s id
  changeClass s id (AlternationClasses.cleanAlt (ranged n) n.runes.length).expression

private def classify (s : State) (id : Nat) : Bool :=
  let re := node s id
  (GoLean.Regexp.Syntax.isCharClass (some ⟨BitVec.ofNat 8 re.op,re.runes⟩)).getD false

private def groups (same : Nat → Nat → Bool) :
    Nat → List Nat → List (List Nat)
  | fuel+1, head :: tail =>
    let run := tail.takeWhile (same head)
    (head :: run) :: groups same fuel (tail.drop run.length)
  | _, _ => []

private def literalKey (s : State) (id : Nat) : Option Int × Nat :=
  let (runes, flags) := ParserLeading.leadingString s.pool id
  (runes.head?, flags)

private def sameLiteral (s : State) (a b : Nat) : Bool :=
  let (first, flag) := literalKey s a
  let (second, other) := literalKey s b
  first.isSome && first == second && flag == other

private def common (left right : List Int) : List Int :=
  ((left.zip right).takeWhile (fun (a,b) => a == b)).map Prod.fst

private def literalPrefix (s : State) (group : List Nat) : List Int × Nat :=
  let heads := group.map (ParserLeading.leadingString s.pool)
  let (first, flags) := heads.head?.getD ([],0)
  (heads.drop 1 |>.foldl (fun soFar (runes,_) => common soFar runes) first, flags)

private def leadingClass (s : State) (id : Nat) : Bool :=
  if id == 0 then false
  else
    let n := node s id
    classify s id ||
      (n.op == 17 && n.minimum == n.maximum && classify s (n.children.head?.getD 0).toNat)

private def sameLeader (s : State) (a b : Nat) : Bool :=
  let first := ParserLeading.leadingRegexp s.pool a
  let second := ParserLeading.leadingRegexp s.pool b
  leadingClass s first && second != 0 &&
    (TreeMetadata.regexpEqual (s.pool.nodes.map (·.node)) first second).toOption.getD false

private def combine (s : State) (prefixId suffix : Nat) : State × Nat :=
  let (s,id) := allocate s 18
  (edit s id fun n => { n with children := [prefixId,suffix] }, id)

private def trimStrings (s : State) (group : List Nat) (count : Nat) : State × List Nat :=
  group.foldl (fun (s,done) item =>
    let (pool,id) := ParserLeading.removeLeadingString s.pool item count
    (checkSmall { s with pool } id, done ++ [id])) (s,[])

private def trimLeaders (s : State) (group : List Nat) : State × List Nat :=
  group.zipIdx.foldl (fun (s,done) (item,i) =>
    let (pool,id) := ParserLeading.removeLeadingRegexp s.pool item (i != 0)
    (checkSmall { s with pool } id, done ++ [id])) (s,[])

private def mergeGroup (s : State) (group : List Nat) : State × Nat :=
  let first := group.head?.getD 0
  let (dst,index) := group.zipIdx.foldl (fun (dst,index) (candidate,i) =>
    let a := node s dst
    let b := node s candidate
    if a.op < b.op || (a.op == b.op && a.runes.length < b.runes.length) then (candidate,i)
    else (dst,index)) (first,0)
  let swapped := (group.set 0 dst).set index first
  let state := (swapped.drop 1).foldl (fun s src =>
    let merged := AlternationClasses.mergeCharClass (ranged (node s dst)) (ranged (node s src))
    recycled (changeClass s dst merged) src) s
  (cleaned state dst,dst)

private def adjacentEmpty (s : State) (ids : List Nat) : List Nat :=
  (ids.zipIdx.filter (fun (id,i) =>
    (node s id).op != 2 || !(ids[i+1]?.any (fun next => (node s next).op == 2)))).map Prod.fst

mutual
private def collapseAux : Nat → State → List Nat → Nat → State × Nat
  | 0, s, input, _ => (s,input.head?.getD 0)
  | fuel+1, s, input, composite =>
    match input with
    | [id] => (s,id)
    | _ =>
      let (s,id) := allocate s composite
      let (s,children) := input.foldl (fun (s,out) child =>
        let n := node s child
        if n.op == composite then (recycled s child,out ++ n.children.map Int.toNat)
        else (s,out ++ [child])) (s,[])
      let s := edit s id fun n => { n with children := children.map Int.ofNat }
      if composite != 19 then (s,id)
      else
        let (s,changed) := factorAux fuel s children
        let s := edit s id fun n => { n with children := changed.map Int.ofNat }
        match changed with
        | [one] => (recycled s id,one)
        | _ => (s,id)

private def factorAux : Nat → State → List Nat → State × List Nat
  | 0, s, input => (s,input)
  | fuel+1, s, input =>
    if input.length < 2 then (s,input)
    else
      let literalGroups := groups (sameLiteral s) input.length input
      let (s,roundOne) := literalGroups.foldl (fun (s,out) group =>
        if group.length ≤ 1 then (s,out ++ group)
        else
          let (runes,flags) := literalPrefix s group
          let (s,id) := allocate s 3
          let s := edit s id fun n => { n with runes, flags }
          let (s,suffixes) := trimStrings s group runes.length
          let (s,suffix) := collapseAux fuel s suffixes 19
          let (s,combined) := combine s id suffix
          (s,out ++ [combined])) (s,[])
      let leadingGroups := groups (sameLeader s) roundOne.length roundOne
      let (s,roundTwo) := leadingGroups.foldl (fun (s,out) group =>
        if group.length ≤ 1 then (s,out ++ group)
        else
          let first := ParserLeading.leadingRegexp s.pool (group.head?.getD 0)
          let (s,children) := trimLeaders s group
          let (s,suffix) := collapseAux fuel s children 19
          let (s,combined) := combine s first suffix
          (s,out ++ [combined])) (s,[])
      let classGroups := groups (fun a b => classify s a && classify s b) roundTwo.length roundTwo
      let (s,roundThree) := classGroups.foldl (fun (s,out) group =>
        if group.length ≤ 1 then (s,out ++ group)
        else let (s,id) := mergeGroup s group; (s,out ++ [id])) (s,[])
      (s,adjacentEmpty s roundThree)
end

def collapse (s : State) (input : List Nat) (composite : Nat) : State × Nat :=
  collapseAux (s.pool.nodes.size+2) s input composite

def factor (s : State) (input : List Nat) : State × List Nat :=
  factorAux (s.pool.nodes.size+2) s input

private def cut (s : State) : State × List Nat :=
  let children := (s.stack.reverse.takeWhile (fun id => (node s id).op < 128)).reverse
  ({ s with stack := s.stack.take (s.stack.length-children.length) }, children)

def concat (s : State) : State × Nat :=
  let (s,parts) := cut (maybeConcat s (-1) 0).1
  let (s,id) := if parts.isEmpty then allocate s 2 else collapse s parts 18
  push s id

def alternate (s : State) : State × Nat :=
  let (s,parts) := cut s
  let (s,id) := match parts.getLast? with
    | none => allocate s 1
    | some last => collapse (cleaned s last) parts 19
  push s id

def swap (s : State) : State × Bool :=
  let changed := AlternationClasses.swapVerticalBar (s.stack.map fun id => (id,ranged (node s id)))
  if !changed.swapped then (s,false)
  else
    let s := changed.stack.foldl (fun s (id,n) => changeClass s id n) s
    let s := if changed.freed == 0 then s else recycled s changed.freed
    ({ s with stack := changed.stack.map Prod.fst },true)

def parseVerticalBar (s : State) : State :=
  let (s,swapped) := swap (concat s).1
  if swapped then s else (op s 129).1

def parseRightParen (s : State) (whole : Bytes) : State × Option (String × Bytes) :=
  let (s, swapped) := swap (concat s).1
  let s := if swapped then { s with stack := s.stack.dropLast } else s
  let s := (alternate s).1
  let bad := some ("unexpected )",whole)
  match s.stack.reverse with
  | result :: marker :: rest =>
    let s := { s with stack := rest.reverse }
    let n := node s marker
    if n.op != 128 then (s,bad)
    else
      let s := { s with flags := BitVec.ofNat 16 n.flags }
      if n.capture == 0 then ((push s result).1,none)
      else
        let s := edit s marker fun old => { old with op := 13, children := [result] }
        ((push s marker).1,none)
  | _ => (s,bad)

theorem collapse_single (s : State) (id composite : Nat) :
    collapse s [id] composite = (s,id) := rfl

theorem factor_empty (s : State) : factor s [] = (s,[]) := rfl

private def initial : State := ⟨⟨#[default],0,0⟩,[],0,0,0,0⟩

theorem concat_empty : (node (concat initial).1 (concat initial).2).op = 2 := rfl

theorem alternate_empty : (node (alternate initial).1 (alternate initial).2).op = 1 := rfl

theorem parseVerticalBar_empty :
    ((parseVerticalBar initial).stack.map (fun i => (node (parseVerticalBar initial) i).op)) = [2,129] := rfl

theorem parseRightParen_empty (whole : Bytes) :
    (parseRightParen initial whole).2 = some ("unexpected )",whole) := rfl

end GoLean.Regexp.Syntax.ParserComposite
