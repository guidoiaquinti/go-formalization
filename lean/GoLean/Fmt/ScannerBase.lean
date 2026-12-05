import GoLean.Fmt.ScannerClasses
import GoLean.Unicode.Utf8.AppendRune

namespace GoLean.Fmt

private def scanText (s : String) : List Nat :=
  s.toUTF8.data.toList.map UInt8.toNat

/-- Go 1.27.0 fmt/scan.go:520–528. -/
def ssOkVerb (verb : Int) (allowed typ : List Nat) : Except (List Nat) Bool :=
  if scanIndexRune allowed verb ≥ 0 then .ok true
  else .error (scanText "bad verb '%" ++ GoLean.Unicode.Utf8.appendRune [] verb ++
    scanText "' for " ++ typ)

/-- Go 1.27.0 fmt/scan.go:569–585. -/
def ssGetBase (verb : Int) : Except (List Nat) (Nat × String) := do
  let _ ← ssOkVerb verb (scanText "bdoUxXv") (scanText "integer")
  return if verb == 98 then (2, "01")
    else if verb == 111 then (8, "01234567")
    else if verb == 120 || verb == 88 || verb == 85 then (16, "0123456789aAbBcCdDeEfF")
    else (10, "0123456789")

/-- Go 1.27.0 fmt/scan.go:615–635. On a string-backed rune reader every
accepted prefix character is ASCII. Lookahead leaves other bytes unread. -/
def ssScanBasePrefix (data : List Nat) : String × Bool × List Nat × Bool :=
  match data with
  | [] => ("0123456789_", false, [], true)
  | 48 :: rest =>
    match rest with
    | [] => ("01234567_", true, [48], true)
    | next :: _ =>
      if next == 98 || next == 66 then ("01_", true, [48,next], false)
      else if next == 111 || next == 79 then ("01234567_", true, [48,next], false)
      else if next == 120 || next == 88 then ("0123456789aAbBcCdDeEfF_", true, [48,next], false)
      else ("01234567_", true, [48], false)
  | _ => ("0123456789_", false, [], false)

theorem ssOkVerb_empty (verb : Int) (typ : List Nat) :
    ssOkVerb verb [] typ =
      .error (scanText "bad verb '%" ++ GoLean.Unicode.Utf8.appendRune [] verb ++
        scanText "' for " ++ typ) := rfl

theorem ssGetBase_hex :
    ssGetBase 120 = .ok (16, "0123456789aAbBcCdDeEfF") ∧
    ssGetBase 88 = .ok (16, "0123456789aAbBcCdDeEfF") ∧
    ssGetBase 85 = .ok (16, "0123456789aAbBcCdDeEfF") :=
  ⟨rfl, rfl, rfl⟩

theorem ssScanBasePrefix_zero :
    ssScanBasePrefix [48] = ("01234567_", true, [48], true) := rfl

end GoLean.Fmt
