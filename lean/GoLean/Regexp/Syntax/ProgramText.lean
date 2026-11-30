import GoLean.Regexp.Syntax.ProgramWalk

namespace GoLean.Regexp.Syntax.ProgramText

open ProgramWalk (Inst)

def errorCodeString (code : List Nat) : List Nat := code

private def bytes (s : String) : List Nat :=
  s.toUTF8.data.toList.map UInt8.toNat

def errorString (code expression : List Nat) : List Nat :=
  bytes "error parsing regexp: " ++ errorCodeString code ++ bytes ": `" ++ expression ++ [96]

def bw (initial : List Nat) (arguments : List (List Nat)) : List Nat :=
  initial ++ arguments.flatten

def u32 (value : BitVec 32) : String := toString value.toNat

private def hex (digits value : Nat) : String :=
  String.ofList ((List.range digits).reverse.map fun i =>
    let nibble := value / 16 ^ i % 16
    Char.ofNat (if nibble < 10 then 48 + nibble else 87 + nibble))

private def quoteRune (input : Int) : String :=
  let n := if input < 0 || input > 0x10ffff || (0xd800 ≤ input && input ≤ 0xdfff)
    then 0xfffd else input.toNat
  match n with
  | 7 => "\\a"
  | 8 => "\\b"
  | 9 => "\\t"
  | 10 => "\\n"
  | 11 => "\\v"
  | 12 => "\\f"
  | 13 => "\\r"
  | 34 => "\\\""
  | 92 => "\\\\"
  | _ =>
    if n < 32 || n == 127 then "\\x" ++ hex 2 n
    else if n < 127 then String.singleton (Char.ofNat n)
    else if n < 65536 then "\\u" ++ hex 4 n else "\\U" ++ hex 8 n

private def quoteRunes (runes : Array Int) : String :=
  "\"" ++ String.join (runes.toList.map quoteRune) ++ "\""

def instString (i : Inst) (nilRunes : Bool) : String :=
  let out := u32 (BitVec.ofNat 32 i.out)
  let arg := u32 (BitVec.ofNat 32 i.arg)
  let arrow := " -> " ++ out
  match i.op with
  | 0 => "alt" ++ arrow ++ ", " ++ arg
  | 1 => "altmatch" ++ arrow ++ ", " ++ arg
  | 2 => "cap " ++ arg ++ arrow
  | 3 => "empty " ++ arg ++ arrow
  | 4 => "match"
  | 5 => "fail"
  | 6 => "nop" ++ arrow
  | 7 =>
    let first := if nilRunes then "rune <nil>" else ""
    let folded := if i.arg % 2 == 1 then "/i" else ""
    first ++ "rune " ++ quoteRunes i.runes ++ folded ++ arrow
  | 8 => "rune1 " ++ quoteRunes i.runes ++ arrow
  | 9 => "any" ++ arrow
  | 10 => "anynotnl" ++ arrow
  | _ => ""

def dumpInst (initial : List Nat) (i : Inst) (nilRunes : Bool) : List Nat :=
  bw initial [bytes (instString i nilRunes)]

def progString (start : Int) (instructions : List (Inst × Bool)) : String :=
  String.join (instructions.zipIdx.map fun ((i, nilRunes), index) =>
    let pc := toString index
    let pad := String.ofList (List.replicate (3 - pc.length) ' ')
    let marker := if Int.ofNat index == start then "*" else ""
    pad ++ pc ++ marker ++ "\t" ++ instString i nilRunes ++ "\n")

def dumpProg (initial : List Nat) (start : Int) (instructions : List (Inst × Bool)) : List Nat :=
  bw initial [bytes (progString start instructions)]

theorem errorCodeString_identity (a : List Nat) : errorCodeString a = a := rfl

theorem errorString_empty :
    errorString [] [] = bytes "error parsing regexp: : ``" := by decide

theorem bw_empty (a : List Nat) : bw a [] = a := by simp [bw]

theorem u32_max : u32 0xffffffff = "4294967295" := by decide

theorem instString_nil : instString ⟨7, 2, 1, #[]⟩ true =
    "rune <nil>rune \"\"/i -> 2" := by decide

theorem dumpInst_match (a : List Nat) :
    dumpInst a ⟨4, 0, 0, #[]⟩ false = a ++ bytes "match" := by simp [dumpInst, bw, instString]

theorem progString_single :
    progString 0 [(⟨5, 0, 0, #[]⟩, false)] = "  0*\tfail\n" := by decide

theorem dumpProg_empty (initial : List Nat) (start : Int) :
    dumpProg initial start [] = initial := by simp [dumpProg, bw, progString, bytes]

end GoLean.Regexp.Syntax.ProgramText
