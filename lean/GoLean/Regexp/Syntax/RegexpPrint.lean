import GoLean.Regexp.Syntax.TreeMetadata
import GoLean.Regexp.Syntax.RangeClass
import GoLean.Strings.EqualFold
import GoLean.Strconv.PrintClassification
import GoLean.Strconv.IntegerFormat
import GoLean.Unicode.Utf8.AppendRune

namespace GoLean.Regexp.Syntax.RegexpPrint

open TreeMetadata (Node)

abbrev Bytes := List Nat
abbrev Flags := BitVec 8
abbrev FlagMap := Option (Array (Option Flags))

private def ascii (s : String) : Bytes := s.toUTF8.data.toList.map UInt8.toNat

private def hex (r : Int) : Bytes :=
  (GoLean.Strconv.integerFormatInt (BitVec.ofInt 64 r) 16).getD []

/-- Go 1.27.0 regexp/syntax/regexp.go:398. Preserves the builder prefix. -/
def escape (dst : Bytes) (rune : Int) (force : Bool) : Bytes :=
  if GoLean.Strconv.PrintClassification.isPrint rune then
    let metacharacters : List Nat := [92,46,43,42,63,40,41,124,91,93,123,125,94,36]
    let escaped := force || metacharacters.contains rune.toNat
    GoLean.Unicode.Utf8.appendRune (dst ++ if escaped then [92] else []) rune
  else
    match rune with
    | 7 => dst ++ [92,97]
    | 12 => dst ++ [92,102]
    | 10 => dst ++ [92,110]
    | 13 => dst ++ [92,114]
    | 9 => dst ++ [92,116]
    | 11 => dst ++ [92,118]
    | _ =>
      let digits := hex rune
      if rune < 256 then dst ++ [92,120] ++ (if digits.length == 1 then [48] else []) ++ digits
      else dst ++ [92,120,123] ++ digits ++ [125]

private def mapGet (map : FlagMap) (id : Nat) : Flags :=
  ((map.bind fun array => array[id]?.join).getD 0)

def addSpan (count start last : Nat) (flags : Flags) (map : FlagMap) : FlagMap :=
  let values := (map.getD (Array.replicate count none)).set! start (some flags)
  let tail := (values[last]?.join).getD 0
  some (values.set! last (some (tail ||| 8)))

private def pairs : List Int → List (Int × Int)
  | lo :: hi :: tail => (lo,hi) :: pairs tail
  | _ => []

private def fold (rune : Int) : Int :=
  Int.ofNat (GoLean.Strings.equalFoldSuccessor rune.toNat)

private def detectsMissing (allowed : Int → Bool) (start : Int) : Nat → Int → Bool
  | 0, _ => false
  | fuel+1, r => r != start && (!allowed r || detectsMissing allowed start fuel (fold r))

private def classSensitive (ranges : List (Int × Int)) : Bool :=
  let allowed := fun r => ranges.any (fun (lo,hi) => lo ≤ r && r ≤ hi)
  ranges.any fun (lo,hi) =>
    let low := max lo 0x41
    let high := min hi 0x1e943
    (List.range (high-low+1).toNat).any fun offset =>
      let rune := low + offset
      detectsMissing allowed rune 3 (fold rune)

structure FlagResult where
  must : Flags
  cant : Flags
  spans : FlagMap

private def result (must cant : Flags) (spans : FlagMap) : FlagResult := ⟨must,cant,spans⟩

structure SpanState where
  must : Flags := 0
  cant : Flags := 0
  allCant : Flags := 0
  start : Nat := 0
  last : Nat := 0
  conflicts : Bool := false
  spans : FlagMap

private def flagsAux (nodes : Array Node) : Nat → Nat → FlagMap → FlagResult
  | 0, _, spans => result 0 0 spans
  | fuel+1, id, spans =>
    let n := nodes[id]!
    match n.op with
    | 3 =>
      let sensitive := n.runes.any (fun r => 0x41 ≤ r && r ≤ 0x1e943 && fold r != r)
      if !sensitive then result 0 0 spans
      else if n.flags.testBit 0 then result 1 0 spans
      else result 0 1 spans
    | 4 => result 0 (if classSensitive (pairs n.runes) then 1 else 0) spans
    | 5 => result 0 4 spans
    | 6 => result 4 0 spans
    | 7 | 8 => result 2 0 spans
    | 10 => result 0 (if n.flags.testBit 8 then 2 else 0) spans
    | 13 | 14 | 15 | 16 | 17 => flagsAux nodes fuel (n.children.head?.getD 0).toNat spans
    | 18 | 19 =>
      let children := n.children.toArray
      let span := fun (q : SpanState) =>
        addSpan nodes.size children[q.start]!.toNat children[q.last]!.toNat q.must q.spans
      let state := n.children.zipIdx.foldl (fun (q : SpanState) (child, i) =>
        let sub := flagsAux nodes fuel child.toNat q.spans
        let q := { q with spans := sub.spans }
        let conflict := (q.must &&& sub.cant) != 0 || (q.cant &&& sub.must) != 0
        let q := if conflict then
          { q with spans := if q.must != 0 then span q else q.spans,
                   must := 0, cant := 0, start := i, conflicts := true }
          else q
        let must := q.must ||| sub.must
        ⟨must, q.cant ||| sub.cant, q.allCant ||| sub.cant,
         if must == 0 && q.start == i then i+1 else q.start,
         if sub.must != 0 then i else q.last, q.conflicts, q.spans⟩) { spans }
      if state.conflicts then result 0 state.allCant (if state.must != 0 then span state else state.spans)
      else result state.must state.cant state.spans
    | _ => result 0 0 spans

/-- Go 1.27.0 regexp/syntax/regexp.go:129. Children of composites are
visited in order, including repeated references in an acyclic graph. -/
def calcFlags (nodes : Array Node) (id : Nat) (spans : FlagMap) : FlagResult :=
  flagsAux nodes (nodes.size+1) id spans

private def bounds (lo hi : Int) : Bytes :=
  let first := escape [] lo (lo == 45)
  if hi == lo then first
  else escape (first ++ if hi == lo+1 then [] else [45]) hi (hi == 45)

private def gaps (bounds : List Int) : List (Int × Int) :=
  (pairs (bounds.drop 1)).map (fun (hi,lo) => (hi+1,lo-1))

private def charClass (runes : List Int) : Bytes :=
  if runes.length % 2 != 0 then ascii "[invalid char class]"
  else if runes.isEmpty then ascii "[^" ++ [92] ++ ascii "x00-" ++ [92] ++ ascii "x{10FFFF}]"
  else
    let negative := runes.head? == some 0 && runes.getLast? == some 0x10ffff && runes.length > 2
    let content := (if negative then gaps runes else pairs runes).flatMap (fun (lo,hi) => bounds lo hi)
    [91] ++ (if negative then [94] else []) ++ content ++ [93]

private def wrap (flags : Flags) : Bytes × Bytes :=
  let extra := flags &&& 231
  let oldPrecedence := flags.getLsbD 4
  let close := flags.getLsbD 3
  let precedence := oldPrecedence && !(extra != 0 && close)
  let opener := if extra == 0 then [] else
    ascii "(?" ++ (if flags.getLsbD 0 then [105] else []) ++
    (if flags.getLsbD 1 then [109] else []) ++ (if flags.getLsbD 2 then [115] else []) ++
    (if (flags &&& 192) != 0 then [45] else []) ++
    (if flags.getLsbD 6 then [109] else []) ++ (if flags.getLsbD 7 then [115] else []) ++ [58]
  (opener ++ (if precedence then ascii "(?:" else []),
   List.replicate ((if close then 1 else 0) + if precedence then 1 else 0) 41)

private def repetition (node : Node) : Bytes :=
  match node.op with
  | 14 => [42]
  | 15 => [43]
  | 16 => [63]
  | _ =>
    let left := [123] ++ ascii (toString node.minimum)
    if node.maximum == node.minimum then left ++ [125]
    else left ++ [44] ++ (if node.maximum < 0 then [] else ascii (toString node.maximum)) ++ [125]

private def writeAux (nodes : Array Node) (spans : FlagMap) : Nat → Nat → Flags → Bytes
  | 0, _, _ => []
  | fuel+1, id, flags =>
    let n := nodes[id]!
    let (opening, closing) := wrap (flags ||| mapGet spans id)
    let child := n.children.head?.getD 0 |>.toNat
    let write := writeAux nodes spans fuel
    let body := match n.op with
      | 1 => ascii "[^" ++ [92] ++ ascii "x00-" ++ [92] ++ ascii "x{10FFFF}]"
      | 2 => ascii "(?:)"
      | 3 => n.runes.flatMap (fun rune => escape [] rune false)
      | 4 => charClass n.runes
      | 5 | 6 => [46]
      | 7 => [94]
      | 8 => [36]
      | 9 => [92,65]
      | 10 => if n.flags.testBit 8 then [36] else [92,122]
      | 11 => [92,98]
      | 12 => [92,66]
      | 13 =>
        let head := if n.name.isEmpty then [40] else ascii "(?P<" ++ n.name ++ [62]
        head ++ (if nodes[child]!.op == 2 then [] else write child (mapGet spans child)) ++ [41]
      | 14 | 15 | 16 | 17 =>
        let sub := nodes[child]!
        let precedes := sub.op > 13 || (sub.op == 3 && sub.runes.length > 1)
        write child (if precedes then 16 else 0) ++ repetition n ++ (if n.flags.testBit 5 then [63] else [])
      | 18 =>
        n.children.flatMap fun i => write i.toNat (if nodes[i.toNat]!.op == 19 then 16 else 0)
      | 19 =>
        List.intercalate [124] (n.children.map (fun i => write i.toNat 0))
      | other => ascii ("<invalid op" ++ toString other ++ ">")
    opening ++ body ++ closing

def writeRegexp (dst : Bytes) (nodes : Array Node) (root : Nat) (flags : Flags) (spans : FlagMap) : Bytes :=
  dst ++ writeAux nodes spans (nodes.size+1) root flags

def regexpString (nodes : Array Node) (root : Nat) : Bytes :=
  let flags := calcFlags nodes root none
  let required := flags.must ||| ((flags.cant &&& 254) <<< 5)
  writeRegexp [] nodes root (if required == 0 then 0 else required ||| 8) flags.spans

theorem escape_newline (dst : Bytes) (force : Bool) : escape dst 10 force = dst ++ [92,110] := rfl

theorem addSpan_allocates (count start last : Nat) (flags : Flags) (map : FlagMap) :
    (addSpan count start last flags map).isSome = true := rfl

theorem calcFlags_dot (spans : FlagMap) : (calcFlags #[{ op := 6 }] 0 spans).must = 4 := rfl

theorem writeRegexp_prefix (dst : Bytes) (nodes : Array Node) (root : Nat) (flags : Flags) (spans : FlagMap) :
    writeRegexp dst nodes root flags spans = dst ++ writeRegexp [] nodes root flags spans := rfl

theorem regexpString_empty : regexpString #[{ op := 2 }] 0 = [40,63,58,41] := rfl

end GoLean.Regexp.Syntax.RegexpPrint
