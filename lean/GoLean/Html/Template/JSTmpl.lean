namespace GoLean.Html.Template

/-- Go 1.27.0 html/template/transition.go:366–397. Codes are exhaustion,
closing backtick, interpolation opening, and unfinished escape. -/
def tJSTmpl (depth : List Int) (bytes : List Nat) : Nat × Nat × List Int :=
  let (status, consumed) := scan 0 bytes
  let nextDepth := if status == 3 then [] else if status == 2 then depth ++ [0] else depth
  (status, consumed, nextDepth)
where
  scan (pos : Nat) : List Nat → Nat × Nat
    | [] => (0, pos)
    | 92 :: [] => (3, pos + 1)
    | 92 :: _ :: rest => scan (pos + 2) rest
    | 36 :: 123 :: _ => (2, pos + 2)
    | 96 :: _ => (1, pos + 1)
    | _ :: rest => scan (pos + 1) rest

theorem tJSTmpl_close (depth : List Int) :
    tJSTmpl depth [96, 255] = (1, 1, depth) := rfl

theorem tJSTmpl_interpolation (depth : List Int) :
    tJSTmpl depth [36, 123, 255] = (2, 2, depth ++ [0]) := rfl

theorem tJSTmpl_unfinishedEscape (depth : List Int) :
    tJSTmpl depth [92, 96, 92] = (3, 3, []) := rfl

end GoLean.Html.Template
