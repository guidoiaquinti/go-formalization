import GoLean.Runtime.PrintHexOptions
import GoLean.Unicode.Utf8.DecodeRuneInString

namespace GoLean.Runtime.PrintQuoted

open GoLean.Runtime.PrintHexOptions (printhexopts)
open GoLean.Unicode.Utf8 (decodeRuneInString)

private def hexEscape (kind : Char) (width : Int) (value : Nat) : List Char :=
  '\\' :: kind :: printhexopts false width value

private def quoteRune (first rune width : Nat) : List Char :=
  if rune == 65533 && width == 1 then hexEscape 'x' 2 first
  else if rune == 10 then ['\\', 'n']
  else if rune == 13 then ['\\', 'r']
  else if rune == 9 then ['\\', 't']
  else if rune == 34 || rune == 92 then ['\\', Char.ofNat rune]
  else if 32 ≤ rune && rune ≤ 126 then [Char.ofNat rune]
  else if rune < 127 then hexEscape 'x' 2 rune
  else if rune < 65536 then hexEscape 'u' 4 rune
  else hexEscape 'U' 8 rune

private def quoteBytes (fuel : Nat) (bytes : List Nat) : List Char :=
  match fuel, bytes with
  | fuel + 1, first :: _ =>
    let (rune, width) := decodeRuneInString bytes
    quoteRune first rune width ++ quoteBytes fuel (bytes.drop (max 1 width))
  | _, _ => []

/-- Diagnostic output of runtime.printquoted for a raw Go string and
sufficient capacity in the normal output path. -/
def printquoted (bytes : List Nat) : List Char :=
  '"' :: (quoteBytes bytes.length bytes ++ ['"'])

private theorem quoteBytes_extra (fuel : Nat) (bytes : List Nat) (enough : bytes.length ≤ fuel) :
    quoteBytes (fuel + 1) bytes = quoteBytes fuel bytes := by
  induction fuel generalizing bytes with
  | zero => cases bytes <;> simp_all [quoteBytes]
  | succ fuel ih =>
    cases bytes with
    | nil => rfl
    | cons first rest =>
      let suffix := (first :: rest).drop (max 1 (decodeRuneInString (first :: rest)).2)
      have fits : suffix.length ≤ fuel := by
        simp only [suffix, List.length_drop, List.length_cons] at *
        omega
      simp only [quoteBytes]
      rw [ih suffix fits]

private theorem quoteBytes_enough (fuel : Nat) (bytes : List Nat) (enough : bytes.length ≤ fuel) :
    quoteBytes fuel bytes = quoteBytes bytes.length bytes := by
  induction fuel with
  | zero =>
    have same : bytes.length = 0 := by omega
    rw [same]
  | succ fuel ih =>
    by_cases fits : bytes.length ≤ fuel
    · rw [quoteBytes_extra fuel bytes fits, ih fits]
    · have same : bytes.length = fuel + 1 := by omega
      rw [same]

private theorem printquoted_step (first rune width : Nat) (rest : List Nat)
    (decoded : decodeRuneInString (first :: rest) = (rune, width)) (positive : 0 < width) :
    let suffix := (first :: rest).drop width
    printquoted (first :: rest) =
      '"' :: (quoteRune first rune width ++ (printquoted suffix).drop 1) := by
  have one : max 1 width = width := by omega
  have fits : ((first :: rest).drop width).length ≤ rest.length := by
    simp only [List.length_drop, List.length_cons]
    omega
  simp only [printquoted, List.length_cons, quoteBytes, decoded, one, List.drop_succ_cons,
    List.drop_zero, List.append_assoc]
  rw [quoteBytes_enough rest.length _ fits]

theorem printquoted_control (b : Nat) (rest : List Nat) (low : b < 32)
    (tab : b ≠ 9) (lineFeed : b ≠ 10) (carriageReturn : b ≠ 13) :
    printquoted (b :: rest) =
      '"' :: ('\\' :: 'x' :: printhexopts false 2 b ++ (printquoted rest).drop 1) := by
  have decoded := GoLean.Unicode.Utf8.decodeRuneInString_ascii b rest (by omega)
  rw [printquoted_step b b 1 rest decoded (by decide)]
  have notReplacement : b ≠ 65533 := by omega
  have notQuote : b ≠ 34 := by omega
  have notSlash : b ≠ 92 := by omega
  have belowASCII : ¬ 32 ≤ b := by omega
  have short : b < 127 := by omega
  simp [quoteRune, hexEscape, notReplacement, notQuote, notSlash, tab, lineFeed, carriageReturn,
    belowASCII, short]

theorem printquoted_nonASCII (first rune width : Nat) (rest : List Nat)
    (decoded : decodeRuneInString (first :: rest) = (rune, width))
    (multi : 1 < width) (lower : 128 ≤ rune) :
    printquoted (first :: rest) = '"' :: ((
      if rune < 65536 then '\\' :: 'u' :: printhexopts false 4 rune
      else '\\' :: 'U' :: printhexopts false 8 rune) ++
      (printquoted ((first :: rest).drop width)).drop 1) := by
  rw [printquoted_step first rune width rest decoded (by omega)]
  have notSingle : width ≠ 1 := by omega
  have noTab : rune ≠ 9 := by omega
  have noLineFeed : rune ≠ 10 := by omega
  have noReturn : rune ≠ 13 := by omega
  have noQuote : rune ≠ 34 := by omega
  have noSlash : rune ≠ 92 := by omega
  have noPlain : ¬ rune ≤ 126 := by omega
  have noShort : ¬ rune < 127 := by omega
  simp [quoteRune, hexEscape, notSingle, noTab, noLineFeed, noReturn, noQuote, noSlash, noPlain, noShort]

theorem printquoted_invalid (first : Nat) (rest : List Nat)
    (decoded : decodeRuneInString (first :: rest) = (65533, 1)) :
    printquoted (first :: rest) =
      '"' :: ('\\' :: 'x' :: printhexopts false 2 first ++ (printquoted rest).drop 1) := by
  rw [printquoted_step first 65533 1 rest decoded (by decide)]
  simp [quoteRune, hexEscape]

theorem printquoted_del (rest : List Nat) :
    printquoted (127 :: rest) = '"' :: (['\\', 'u', '0', '0', '7', 'f'] ++ (printquoted rest).drop 1) := by
  have decoded := GoLean.Unicode.Utf8.decodeRuneInString_ascii 127 rest (by decide)
  rw [printquoted_step 127 127 1 rest decoded (by decide)]
  rfl

theorem printquoted_newline (rest : List Nat) :
    printquoted (10 :: rest) = '"' :: '\\' :: 'n' :: (printquoted rest).drop 1 := by
  have decoded := GoLean.Unicode.Utf8.decodeRuneInString_ascii 10 rest (by decide)
  rw [printquoted_step 10 10 1 rest decoded (by decide)]
  rfl

theorem printquoted_return (rest : List Nat) :
    printquoted (13 :: rest) = '"' :: '\\' :: 'r' :: (printquoted rest).drop 1 := by
  have decoded := GoLean.Unicode.Utf8.decodeRuneInString_ascii 13 rest (by decide)
  rw [printquoted_step 13 13 1 rest decoded (by decide)]
  rfl

theorem printquoted_tab (rest : List Nat) :
    printquoted (9 :: rest) = '"' :: '\\' :: 't' :: (printquoted rest).drop 1 := by
  have decoded := GoLean.Unicode.Utf8.decodeRuneInString_ascii 9 rest (by decide)
  rw [printquoted_step 9 9 1 rest decoded (by decide)]
  rfl

theorem printquoted_quote (rest : List Nat) :
    printquoted (34 :: rest) = '"' :: '\\' :: '"' :: (printquoted rest).drop 1 := by
  have decoded := GoLean.Unicode.Utf8.decodeRuneInString_ascii 34 rest (by decide)
  rw [printquoted_step 34 34 1 rest decoded (by decide)]
  rfl

theorem printquoted_backslash (rest : List Nat) :
    printquoted (92 :: rest) = '"' :: '\\' :: '\\' :: (printquoted rest).drop 1 := by
  have decoded := GoLean.Unicode.Utf8.decodeRuneInString_ascii 92 rest (by decide)
  rw [printquoted_step 92 92 1 rest decoded (by decide)]
  rfl

theorem printquoted_named_before (rest : List Nat) :
    printquoted (10 :: 13 :: 9 :: 34 :: 92 :: rest) =
      '"' :: (['\\', 'n', '\\', 'r', '\\', 't', '\\', '"', '\\', '\\'] ++ (printquoted rest).drop 1) := by
  simp only [printquoted_newline, printquoted_return, printquoted_tab, printquoted_quote,
    printquoted_backslash, List.drop_succ_cons, List.drop_zero, List.cons_append, List.nil_append]

theorem printquoted_empty : printquoted [] = ['"', '"'] := rfl

theorem printquoted_printable (b : Nat) (rest : List Nat) (low : 32 ≤ b) (high : b ≤ 126)
    (quote : b ≠ 34) (slash : b ≠ 92) :
    printquoted (b :: rest) = '"' :: Char.ofNat b :: (printquoted rest).drop 1 := by
  have ascii : b < 128 := by omega
  have noReplacement : b ≠ 65533 := by omega
  have noTab : b ≠ 9 := by omega
  have noNewline : b ≠ 10 := by omega
  have noReturn : b ≠ 13 := by omega
  simp [printquoted, quoteBytes, GoLean.Unicode.Utf8.decodeRuneInString_ascii b rest ascii,
    quoteRune, low, high, quote, slash, noReplacement, noTab, noNewline, noReturn]

theorem printquoted_named :
    String.ofList (printquoted [10, 13, 9, 34, 92]) = "\"\\n\\r\\t\\\"\\\\\"" := by decide

theorem printquoted_replacement :
    String.ofList (printquoted [239, 191, 189, 255]) = "\"\\ufffd\\xff\"" := by decide

theorem printquoted_boundaries :
    String.ofList (printquoted [0, 127, 194, 128, 239, 191, 191, 240, 144, 128, 128]) =
      "\"\\x00\\u007f\\u0080\\uffff\\U00010000\"" := by decide

end GoLean.Runtime.PrintQuoted
