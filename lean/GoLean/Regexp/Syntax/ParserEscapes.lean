import GoLean.Regexp.Syntax.ClassExpansion
import GoLean.Regexp.Syntax.LexicalHelpers

namespace GoLean.Regexp.Syntax.ParserEscapes

open ClassExpansion

abbrev Bytes := List Nat

abbrev Issue := String × Bytes

private def ascii (s : String) : Bytes := s.toUTF8.data.toList.map UInt8.toNat

private def decode (s : Bytes) : Except Issue (Nat × Bytes) :=
  (nextRune s).mapError fun suffix => ("invalid UTF-8", suffix)

private def consumed (s rest : Bytes) : Issue :=
  ("invalid escape sequence", s.take (s.length - rest.length))

private def isOctal (b : Nat) : Bool := 48 ≤ b && b ≤ 55

private def cEscape : Nat → Option Nat
  | 97 => some 7
  | 102 => some 12
  | 110 => some 10
  | 114 => some 13
  | 116 => some 9
  | 118 => some 11
  | _ => none

private def braced (source : Bytes) : Nat → Bytes → Nat → Bool → Except Issue (Nat × Bytes)
  | 0, rest, _, _ => .error (consumed source rest)
  | fuel + 1, input, value, nonempty => do
    if input.isEmpty then throw (consumed source [])
    let (c, rest) ← decode input
    if c == 125 then
      if nonempty then pure (value, rest) else throw (consumed source rest)
    else
      let digit := unhex c
      let next := value * 16 + digit.toNat
      if digit < 0 || next > 0x10ffff then throw (consumed source rest)
      else braced source fuel rest next true

private def hexadecimal (source rest : Bytes) : Except Issue (Nat × Bytes) := do
  if rest.isEmpty then throw (consumed source rest)
  let (first, tail) ← decode rest
  if first == 123 then braced source (tail.length + 1) tail 0 false
  else
    let (second, leftover) ← decode tail
    let x := unhex first
    let y := unhex second
    if x < 0 || y < 0 then throw (consumed source leftover)
    else pure (x.toNat * 16 + y.toNat, leftover)

/-- Go 1.27.0 regexp/syntax/parse.go:1445. The source begins with a backslash. -/
def parseEscape (source : Bytes) : Except Issue (Nat × Bytes) := do
  let input := source.drop 1
  if input.isEmpty then throw ("trailing backslash at end of expression", [])
  let (c, rest) ← decode input
  if isOctal c then
    if c != 48 && !isOctal (rest.head?.getD 0) then throw (consumed source rest)
    let digits := (rest.take 2).takeWhile isOctal
    return (digits.foldl (fun n d => n * 8 + d - 48) (c - 48), rest.drop digits.length)
  else if c == 120 then hexadecimal source rest
  else if let some result := cEscape c then pure (result, rest)
  else if c < 128 && !isalnum c then pure (c, rest)
  else throw (consumed source rest)

def parseClassChar (s whole : Bytes) : Except Issue (Nat × Bytes) :=
  match s with
  | [] => .error ("missing closing ]", whole)
  | 92 :: _ => parseEscape s
  | _ => decode s

structure Group where
  negative : Bool
  ranges : List RuneRange

private def digits : List RuneRange := [(48, 57)]
private def capital : List RuneRange := [(65, 90)]
private def small : List RuneRange := [(97, 122)]
private def letters : List RuneRange := capital ++ small
private def word : List RuneRange := digits ++ capital ++ [(95, 95)] ++ small

private def posix (name : Bytes) : Option (List RuneRange) :=
  [
    ("alnum", digits ++ letters), ("alpha", letters), ("ascii", [(0, 127)]),
    ("blank", [(9, 9), (32, 32)]), ("cntrl", [(0, 31), (127, 127)]),
    ("digit", digits), ("graph", [(33, 126)]), ("lower", small),
    ("print", [(32, 126)]), ("punct", [(33, 47), (58, 64), (91, 96), (123, 126)]),
    ("space", [(9, 13), (32, 32)]), ("upper", capital), ("word", word),
    ("xdigit", digits ++ [(65, 70), (97, 102)])
  ].findSome? fun (key, ranges) => if ascii key == name then some ranges else none

private def perlGroup (key : Nat) : Option Group :=
  let lower := key ||| 32
  let ranges := match lower with
    | 100 => some digits
    | 115 => some [(9, 10), (12, 13), (32, 32)]
    | 119 => some word
    | _ => none
  ranges.map (fun members => ⟨key != lower, members⟩)

/-- Returned scratch is the visible parser temporary slice after in-place
sorting and merging. The parser retains the unshortened slice length. -/
def appendGroup (dst : ClassStore) (scratch : List RuneRange) (g : Group) (fold : Bool) :
    ClassStore × List RuneRange :=
  let (members, tmp) :=
    if fold then
      cleanClass (appendFoldedClass ⟨[], scratch, true⟩ g.ranges).visible
    else (g.ranges, scratch)
  (if g.negative then appendNegatedClass dst members else appendClass dst members, tmp)

abbrev Match := Option (ClassStore × List RuneRange × Bytes)

def parsePerlClassEscape (s : Bytes) (dst : ClassStore) (scratch : List RuneRange)
    (fold perl : Bool) : Match := do
  let 92 :: key :: rest := s | none
  if !perl then none
  else
    let group ← perlGroup key
    let (out, work) := appendGroup dst scratch group fold
    some (out, work, rest)

private def classClose : Nat → Bytes → Option Nat
  | n, 58 :: 93 :: _ => some n
  | n, _ :: rest => classClose (n+1) rest
  | _, [] => none

def parseNamedClass (s : Bytes) (dst : ClassStore) (scratch : List RuneRange) (fold : Bool) :
    Except Issue Match := do
  let 91 :: 58 :: body := s | return none
  let some len := classClose 0 body | return none
  let name := body.take len
  let neg := name.head? == some 94
  let some members := posix (if neg then name.drop 1 else name)
    | throw ("invalid character class range", s.take (len+4))
  let (out, work) := appendGroup dst scratch ⟨neg, members⟩ fold
  return some (out, work, body.drop (len+2))

theorem parseEscape_trailing :
    parseEscape [92] = .error ("trailing backslash at end of expression", []) := rfl

theorem parseClassChar_empty (whole : Bytes) :
    parseClassChar [] whole = .error ("missing closing ]", whole) := rfl

theorem parsePerlClassEscape_disabled (s : Bytes) (dst : ClassStore) (tmp : List RuneRange) (fold : Bool) :
    parsePerlClassEscape s dst tmp fold false = none := by
  cases s with
  | nil => rfl
  | cons x xs =>
    simp [parsePerlClassEscape]
    split <;> rfl

theorem parseNamedClass_empty (dst : ClassStore) (tmp : List RuneRange) (fold : Bool) :
    parseNamedClass [] dst tmp fold = .ok none := rfl

theorem appendGroup_withoutFold (dst : ClassStore) (tmp : List RuneRange) (g : Group) :
    (appendGroup dst tmp g false).2 = tmp := rfl

end GoLean.Regexp.Syntax.ParserEscapes
