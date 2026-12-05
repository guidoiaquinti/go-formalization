import GoLean.Unicode.Utf8.DecodeRuneInString

namespace GoLean.Path.Filepath

private def decodeEsc : List Nat → Nat × List Nat × Bool
  | [] => (0, [], true)
  | byte :: tail =>
    let (rune, width) := GoLean.Unicode.Utf8.decodeNonempty byte tail
    let rest := (byte :: tail).drop width
    (rune, rest, (rune == 0xfffd && width == 1) || rest.isEmpty)

def getEsc (windows : Bool) : List Nat → Nat × List Nat × Bool
  | [] => (0, [], true)
  | first :: tail =>
    if first = 45 || first = 93 then (0, [], true)
    else if !windows && first = 92 then decodeEsc tail
    else decodeEsc (first :: tail)

theorem getEsc_empty (windows : Bool) : getEsc windows [] = (0, [], true) := rfl

theorem getEsc_hyphen (windows : Bool) (rest : List Nat) :
    getEsc windows (45 :: rest) = (0, [], true) := rfl

theorem getEsc_escapes :
    getEsc false [92, 93, 120] = (93, [120], false) ∧
    getEsc true [92, 93, 120] = (92, [93, 120], false) := by decide

theorem getEsc_errorRemainder :
    getEsc false [255, 120] = (0xfffd, [120], true) ∧
    getEsc false [0xef, 0xbf, 0xbd, 120] = (0xfffd, [120], false) := by decide

/-- Find the rune operand before decoding it. An escape quotes the first
byte in a slash-only pattern, even if it is otherwise a range delimiter. -/
private def escOperand (windows : Bool) (chunk : List Nat) : List Nat :=
  match chunk.head? with
  | none | some 45 | some 93 => []
  | some 92 => if windows then chunk else chunk.drop 1
  | some _ => chunk

theorem getEsc_spec (windows : Bool) (chunk : List Nat) :
    getEsc windows chunk =
      let operand := escOperand windows chunk
      if operand = [] then (0, [], true)
      else
        let (rune, width) := GoLean.Unicode.Utf8.decodeRuneInString operand
        (rune, operand.drop width,
          decide ((rune = 0xfffd ∧ width = 1) ∨ operand.length ≤ width)) := by
  have decode (bytes : List Nat) :
      decodeEsc bytes = (if bytes = [] then (0, [], true)
        else let (rune, width) := GoLean.Unicode.Utf8.decodeRuneInString bytes
             (rune, bytes.drop width,
               decide ((rune = 0xfffd ∧ width = 1) ∨ bytes.length ≤ width))) := by
    cases bytes with
    | nil => rfl
    | cons first tail =>
      cases h : GoLean.Unicode.Utf8.decodeNonempty first tail with
      | mk rune width =>
        have empty : ((first :: tail).drop width).isEmpty =
            decide ((first :: tail).length ≤ width) := by
          rw [Bool.eq_iff_iff]
          simp [List.drop_eq_nil_iff]
        simp [decodeEsc, GoLean.Unicode.Utf8.decodeRuneInString, h, empty,
          Bool.beq_eq_decide_eq]
  cases chunk with
  | nil => rfl
  | cons first tail =>
    by_cases hyphen : first = 45
    · subst first
      rfl
    by_cases bracket : first = 93
    · subst first
      rfl
    by_cases escape : first = 92
    · subst first
      cases windows
      · simpa [getEsc, escOperand] using decode tail
      · simpa [getEsc, escOperand] using decode (92 :: tail)
    · have h : escOperand windows (first :: tail) = first :: tail := by
        simp [escOperand]
      rw [show escOperand windows (first :: tail) = first :: tail from h]
      simpa [getEsc, hyphen, bracket, escape] using decode (first :: tail)

end GoLean.Path.Filepath
