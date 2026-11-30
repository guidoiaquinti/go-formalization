namespace GoLean.Html.Template

/-- Go 1.27.0 html/template/transition.go:401–465. Result codes distinguish
exhaustion, a closing delimiter, an unfinished escape, and an open class. -/
def tJSDelimited (mode : Nat) (bytes : List Nat) : Nat × Nat :=
  scan false 0 0 bytes
where
  lower (b : Nat) := if 65 ≤ b && b ≤ 90 then b + 32 else b
  scan (inClass : Bool) (previous pos : Nat) : List Nat → Nat × Nat
    | [] => (if inClass then 3 else 0, pos)
    | b :: rest =>
      if b == 92 then
        match rest with
        | [] => (2, pos + 1)
        | escaped :: tail => scan inClass escaped (pos + 2) tail
      else if mode == 2 && b == 91 then scan true b (pos + 1) rest
      else if mode == 2 && b == 93 then scan false b (pos + 1) rest
      else if mode == 2 && b == 47 then
        if previous == 60 && ((rest.take 6).map lower == [115, 99, 114, 105, 112, 116]) then
          match rest with
          | next :: tail => scan inClass next (pos + 2) tail
          | [] => (1, pos + 1)
        else if inClass then scan inClass b (pos + 1) rest
        else (1, pos + 1)
      else if (mode == 0 && b == 34) || (mode == 1 && b == 39) then (1, pos + 1)
      else scan inClass b (pos + 1) rest

theorem tJSDelimited_closingQuote :
    tJSDelimited 0 [34, 255] = (1, 1) ∧
    tJSDelimited 1 [39, 255] = (1, 1) := ⟨rfl, rfl⟩

theorem tJSDelimited_unfinishedEscape (mode : Nat) :
    tJSDelimited mode [92] = (2, 1) := rfl

theorem tJSDelimited_openClass :
    tJSDelimited 2 [91, 47] = (3, 2) := rfl

theorem tJSDelimited_closeAfterClass :
    tJSDelimited 2 [91, 47, 93, 47, 255] = (1, 4) := rfl

end GoLean.Html.Template
