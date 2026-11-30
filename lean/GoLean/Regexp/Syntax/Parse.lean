import GoLean.Regexp.Syntax.ParserComposite
import GoLean.Regexp.Syntax.ParserEscapes
import GoLean.Regexp.Syntax.UnicodeClasses

namespace GoLean.Regexp.Syntax.Parse

open ParserStack (State Flags Bytes Outcome node edit allocate recycled push literal op repeatOp parsePerlFlags)
open ParserComposite (concat alternate swap parseRightParen parseVerticalBar)
open ParserEscapes (parseEscape parseClassChar parseNamedClass parsePerlClassEscape)
open UnicodeClasses (Catalog Aliases parseUnicodeClass)
open TreeMetadata (Node)

structure Machine where
  parser : State
  scratch : List RuneRange := []

abbrev Issue := String × Bytes

private def classBuffer : ClassStore := ⟨[],[(0,0)],true⟩

private def flatten (pairs : List RuneRange) : List Int := pairs.flatMap (fun (lo,hi) => [lo,hi])

private def classRange (s whole : Bytes) : Except Issue (RuneRange × Bytes) := do
  let (lo, tail) ← parseClassChar s whole
  match tail with
  | 45 :: first :: rest =>
    if first == 93 then return ((lo,lo),tail)
    let (hi, rest) ← parseClassChar (first :: rest) whole
    if hi < lo then throw ("invalid character class range", s.take (s.length-rest.length))
    return ((lo,hi),rest)
  | _ => return ((lo,lo),tail)

private def classPart (catalog : Catalog) (aliases : Aliases) (flags : Flags) (s whole : Bytes)
    (dst : ClassStore) (scratch : List RuneRange) : Except Issue (ClassStore × List RuneRange × Bytes) := do
  let fold := flags.getLsbD 0
  if let some found ← parseNamedClass s dst scratch fold then return found
  if let some found ← parseUnicodeClass catalog aliases s dst scratch fold (flags.getLsbD 7) then
    return (found.destination, found.scratch, found.rest)
  if let some found := parsePerlClassEscape s dst scratch fold (flags.getLsbD 6) then return found
  let (r,rest) ← classRange s whole
  let added := if fold then ClassExpansion.appendFoldedRange dst r else appendRange dst r
  return (added,scratch,rest)

private def classLoop (catalog : Catalog) (aliases : Aliases) (flags : Flags) (whole : Bytes) :
    Nat → Bytes → ClassStore → List RuneRange → Bool →
      List RuneRange × Except Issue (ClassStore × Bytes)
  | 0, _, _, scratch, _ => (scratch,.error ("missing closing ]",whole))
  | fuel+1, s, dst, scratch, first =>
    if !first && s.head? == some 93 then (scratch,.ok (dst,s.drop 1))
    else if !first && !flags.getLsbD 6 && s.head? == some 45 && s[1]? != some 93 then
      let (_, size) := GoLean.Unicode.Utf8.decodeRuneInString (s.drop 1)
      (scratch,.error ("invalid character class range", s.take (1+size)))
    else
      match classPart catalog aliases flags s whole dst scratch with
      | .error problem => (scratch,.error problem)
      | .ok (added, updated, rest) => classLoop catalog aliases flags whole fuel rest added updated false

/-- Go 1.27.0 regexp/syntax/parse.go:1836. The input starts with '['.
Uses the already modeled sub-parsers and ordered class operations. -/
def parseClass (catalog : Catalog) (aliases : Aliases) (m : Machine) (s : Bytes) :
    Machine × Outcome :=
  let (allocated,id) := allocate m.parser 4
  let flags := allocated.flags
  let parser := edit allocated id fun n => { n with flags := flags.toNat }
  let tail := s.drop 1
  let negative := tail.head? == some 94
  let tail := if negative then tail.drop 1 else tail
  let start := if negative && !flags.getLsbD 2 then appendRange classBuffer (10,10) else classBuffer
  let (scratch, body) := classLoop catalog aliases flags s (s.length+1) tail start m.scratch true
  match body with
  | .error issue => (⟨parser,scratch⟩,.error issue)
  | .ok (result,rest) =>
    let ranges := (ClassExpansion.cleanClass result.visible).1
    let ranges := if negative then (negateClass ⟨ranges,[],false⟩).visible else ranges
    let prepared := edit parser id fun n => { n with runes := flatten ranges }
    (⟨(push prepared id).1,scratch⟩,.ok rest)

private def cutQuote : Bytes → Bytes × Bytes
  | 92 :: 69 :: rest => ([],rest)
  | b :: rest => let (head, tail) := cutQuote rest; (b::head,tail)
  | [] => ([],[])

private def literalText : Nat → State → Bytes → Except Issue State
  | 0, s, _ | _, s, [] => .ok s
  | fuel+1, s, text => do
    let (r,rest) ← (nextRune text).mapError (fun suffix => ("invalid UTF-8",suffix))
    literalText fuel (literal s r) rest

private def setClass (m : Machine) (id : Nat) (dst : ClassStore) (scratch : List RuneRange) : Machine :=
  let parser := edit m.parser id fun n => { n with runes := flatten dst.visible }
  ⟨(push parser id).1,scratch⟩

private def escapeStep (catalog : Catalog) (aliases : Aliases) (m : Machine) (s : Bytes) :
    Except Issue (Machine × Bytes) := do
  let perl := m.parser.flags.getLsbD 6
  let kind := s[1]?.getD 0
  let preset := match kind with
    | 65 => 9
    | 98 => 11
    | 66 => 12
    | 122 => 10
    | _ => 0
  if perl && preset != 0 then return ({ m with parser := (op m.parser preset).1 },s.drop 2)
  if perl && kind == 67 then throw ("invalid escape sequence", s.take 2)
  if perl && kind == 81 then
    let (text,rest) := cutQuote (s.drop 2)
    let parser ← literalText text.length m.parser text
    return ({ m with parser },rest)
  let (parser,id) := allocate m.parser 4
  let flags := parser.flags
  let parser := edit parser id fun n => { n with flags := flags.toNat }
  let m := { m with parser }
  if let some found ← parseUnicodeClass catalog aliases s classBuffer m.scratch (flags.getLsbD 0) (flags.getLsbD 7) then
    return (setClass m id found.destination found.scratch,found.rest)
  if let some (dst,scratch,rest) := parsePerlClassEscape s classBuffer m.scratch (flags.getLsbD 0) perl then
    return (setClass m id dst scratch,rest)
  let (r, rest) ← parseEscape s
  return ({ m with parser := literal (recycled parser id) r },rest)

private def groupStart (m : Machine) (s : Bytes) : Except Issue (Machine × Bytes) := do
  if m.parser.flags.getLsbD 6 && s[1]? == some 63 then
    let (parser, result) := parsePerlFlags m.parser s
    let rest ← result
    return ({ m with parser },rest)
  let capture := m.parser.captureCount+1
  let (opened,id) := op { m.parser with captureCount := capture } 128
  let parser := edit opened id fun n => { n with capture }
  return ({ m with parser },s.drop 1)

private def scanStep (catalog : Catalog) (aliases : Aliases) (whole : Bytes)
    (m : Machine) (s last : Bytes) : Except Issue (Machine × Bytes × Bytes) := do
  let tail := s.drop 1
  let ordinary (r : Int) := ({ m with parser := literal m.parser r },tail,[])
  let operate (code : Nat) := ({ m with parser := (op m.parser code).1 },tail,[])
  let applyRepeat (code : Nat) (min max : Int) (after : Bytes) : Except Issue (Machine × Bytes × Bytes) := do
    let (parser,result) := repeatOp m.parser code min max s after last
    let rest ← result
    return ({ m with parser },rest,s)
  match s.head?.getD 0 with
  | 40 => let (next,rest) ← groupStart m s; return (next,rest,[])
  | 124 => return ({ m with parser := parseVerticalBar m.parser },tail,[])
  | 41 =>
    let (parser,result) := parseRightParen m.parser whole
    if let some issue := result then throw issue
    return ({ m with parser },tail,[])
  | 94 => return operate (if m.parser.flags.getLsbD 4 then 9 else 7)
  | 36 =>
    if m.parser.flags.getLsbD 4 then
      let (parser,id) := op m.parser 10
      let parser := edit parser id fun n => { n with flags := n.flags ||| 256 }
      return ({ m with parser },tail,[])
    else return operate 8
  | 46 => return operate (if m.parser.flags.getLsbD 3 then 6 else 5)
  | 91 => let (next,out) := parseClass catalog aliases m s; let rest ← out; return (next,rest,[])
  | 42 => applyRepeat 14 0 0 tail
  | 43 => applyRepeat 15 0 0 tail
  | 63 => applyRepeat 16 0 0 tail
  | 123 =>
    let counted := GoLean.Regexp.Syntax.parseRepeat s
    if !counted.ok then return ordinary 123
    if counted.low < 0 || counted.low > 1000 || counted.high > 1000 ||
        (counted.high ≥ 0 && counted.low > counted.high) then
      throw ("invalid repeat count", s.take (s.length-counted.rest.length))
    applyRepeat 17 counted.low counted.high counted.rest
  | 92 => let (next,rest) ← escapeStep catalog aliases m s; return (next,rest,[])
  | _ =>
    let (r,rest) ← (nextRune s).mapError (fun suffix => ("invalid UTF-8",suffix))
    return ({ m with parser := literal m.parser r },rest,[])

private def scan (catalog : Catalog) (aliases : Aliases) (whole : Bytes) :
    Nat → Machine → Bytes → Bytes → Except Issue Machine
  | 0, m, _, _ | _, m, [], _ => .ok m
  | fuel+1, m, s, previous => do
    let (m,rest,last) ← scanStep catalog aliases whole m s previous
    scan catalog aliases whole fuel m rest last

def initial (flags : Flags) : Machine := ⟨⟨⟨#[default],0,0⟩,[],flags,0,0,0⟩,[]⟩

structure Parsed where
  nodes : Array Node
  root : Nat

/-- Go 1.27.0 regexp/syntax/parse.go:891. The model works in the bounded
domain that stays below the independently modeled parser resource limits. -/
def parse (catalog : Catalog) (aliases : Aliases) (s : Bytes) (flags : Flags) : Except Issue Parsed := do
  if flags.getLsbD 1 then
    if let some suffix := checkUTF8 s then throw ("invalid UTF-8",suffix)
    return ⟨#[ParserLeading.literalRegexp s flags.toNat],0⟩
  let machine ← scan catalog aliases s s.length (initial flags) s []
  let (parser,swapped) := swap (concat machine.parser).1
  let parser := if swapped then { parser with stack := parser.stack.dropLast } else parser
  let parser := (alternate parser).1
  match parser.stack with
  | [root] => return ⟨parser.pool.nodes.map (·.node),root⟩
  | _ => throw ("missing closing )",s)

def publicParse (catalog : Catalog) (aliases : Aliases) (s : Bytes) (flags : Flags) :
    Except Issue Parsed := parse catalog aliases s flags

theorem parseClass_missing (catalog : Catalog) (aliases : Aliases) :
    (parseClass catalog aliases (initial 0) [91]).2 = .error ("missing closing ]",[91]) := rfl

theorem parse_loneEscape (catalog : Catalog) (aliases : Aliases) :
    parse catalog aliases [92] 0 = .error ("trailing backslash at end of expression",[]) := rfl

theorem publicParse_wraps (catalog : Catalog) (aliases : Aliases) (s : Bytes) (flags : Flags) :
    publicParse catalog aliases s flags = parse catalog aliases s flags := rfl

end GoLean.Regexp.Syntax.Parse
