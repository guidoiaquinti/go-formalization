import GoLean.Unicode.Utf8.AppendRune
import GoLean.Unicode.Utf8.DecodeRuneInString

namespace GoLean.Encoding.Json.Pointer

open GoLean.Unicode.Utf8

def unescapePointerToken : List Nat → List Nat
  | 126 :: 48 :: tail => 126 :: unescapePointerToken tail
  | 126 :: 49 :: tail => 47 :: unescapePointerToken tail
  | byte :: tail => byte :: unescapePointerToken tail
  | [] => []

private def appendEscaped : Nat → List Nat → List Nat → List Nat
  | 0, out, _ => out
  | _ + 1, out, [] => out
  | fuel + 1, out, bytes =>
    let (rune, width) := decodeRuneInString bytes
    let next :=
      if rune == 126 then out ++ [126, 48]
      else if rune == 47 then out ++ [126, 49]
      else appendRune out (Int.ofNat rune)
    appendEscaped fuel next (bytes.drop width)

def appendEscapePointerName (out name : List Nat) : List Nat :=
  appendEscaped name.length out name

def appendToken (pointer token : List Nat) : List Nat :=
  appendEscapePointerName (pointer ++ [47]) token

def contains (pointer child : List Nat) : Bool :=
  child.take pointer.length == pointer &&
    match child.drop pointer.length with
    | [] => true
    | byte :: _ => byte == 47

def parent (pointer : List Nat) : List Nat :=
  List.intercalate [47] (pointer.splitOn 47).dropLast

def lastToken (pointer : List Nat) : List Nat :=
  unescapePointerToken ((pointer.splitOn 47).getLast?.getD [])

structure TokenPass where
  yielded : List (List Nat)
  remainder : List Nat

private def tokenPass : Nat → Nat → List Nat → TokenPass
  | 0, _, pointer => ⟨[], pointer⟩
  | _ + 1, 0, pointer => ⟨[], pointer⟩
  | _ + 1, _ + 1, [] => ⟨[], []⟩
  | fuel + 1, count + 1, pointer =>
    let trimmed := if pointer.head? == some 47 then pointer.drop 1 else pointer
    let token := trimmed.takeWhile (· != 47)
    let decoded := unescapePointerToken token
    if count == 0 then ⟨[decoded], trimmed⟩
    else
      let result := tokenPass fuel count (trimmed.drop token.length)
      ⟨decoded :: result.yielded, result.remainder⟩

/-- The remainder is the cursor captured by the returned iterator closure. -/
def resumeTokens (pointer : List Nat) (stop : Nat) : TokenPass :=
  tokenPass (pointer.length + 1) stop pointer

def tokens (pointer : List Nat) : List (List Nat) :=
  (resumeTokens pointer (pointer.length + 1)).yielded

private def validBody : Nat → List Nat → Bool
  | 0, bytes => bytes.isEmpty
  | _ + 1, [] => true
  | fuel + 1, bytes =>
    let (rune, width) := decodeRuneInString bytes
    if rune == 65533 && width == 1 then false
    else if rune == 126 && !([48, 49].contains (bytes[1]?.getD 0)) then false
    else validBody fuel (bytes.drop width)

def isValid (pointer : List Nat) : Bool :=
  match pointer with
  | [] => true
  | 47 :: tail => validBody tail.length tail
  | _ => false

theorem unescapePointerToken_singlePass : unescapePointerToken [126,48,49] = [126,49] := rfl
theorem appendEscapePointerName_invalid : appendEscapePointerName [] [255] = [239,191,189] := rfl
theorem appendToken_empty : appendToken [47,97] [] = [47,97,47] := rfl
theorem contains_atBoundary : contains [47,97] [47,97,98] = false := rfl
theorem parent_twoTokens : parent [47,97,47,98] = [47,97] := rfl
theorem lastToken_nested : lastToken [47,97,47,126,49] = [47] := rfl
theorem tokens_reenter :
    let first := resumeTokens [47,97,47,98] 2
    first.yielded = tokens [47,97,47,98] ∧
      (resumeTokens first.remainder 4).yielded = [[98]] := ⟨rfl,rfl⟩
theorem tokens_emptyItem : tokens [47,47] = [[],[]] := rfl
theorem isValid_invalidTilde : isValid [47,126] = false := rfl

end GoLean.Encoding.Json.Pointer
