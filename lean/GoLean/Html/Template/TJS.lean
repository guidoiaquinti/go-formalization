import GoLean.Html.Template.JSContext

namespace GoLean.Html.Template

/-- Go 1.27.0 html/template/transition.go:284–364. The state is projected
to its JavaScript lexical fields and the live brace stack. -/
def tJS (prior : BitVec 8) (depth : List Int) (bytes : List Nat) :
    Nat × BitVec 8 × List Int × Nat :=
  let special (b : Nat) := [34, 96, 39, 47, 123, 125, 60, 45, 35].contains b
  let ordinary := bytes.takeWhile (fun b => !special b)
  let js := JSContext.nextJSCtx ordinary prior
  let used := ordinary.length + 1
  match bytes.drop ordinary.length with
  | [] => (10, js, depth, ordinary.length)
  | b :: rest =>
    match b with
    | 34 => (11, 0, depth, used)
    | 39 => (12, 0, depth, used)
    | 96 => (13, 0, depth, used)
    | 47 =>
      if rest.head? == some 47 then (16, js, depth, used + 1)
      else if rest.head? == some 42 then (15, js, depth, used + 1)
      else if js == 0 then (14, js, depth, used)
      else if js == 1 then (10, 0, depth, used)
      else (27, 0, [], bytes.length)
    | 60 =>
      if rest.take 3 == [33, 45, 45] then (17, js, depth, used + 3)
      else (10, js, depth, used)
    | 45 =>
      if rest.take 2 == [45, 62] then (18, js, depth, used + 2)
      else (10, js, depth, used)
    | 35 =>
      if rest.head? == some 33 then (16, js, depth, used + 1)
      else (10, js, depth, used)
    | 123 =>
      let stack := match depth.reverse with
        | [] => []
        | last :: tail => ((last + 1) :: tail).reverse
      (10, JSContext.nextJSCtx [123] js, stack, used)
    | 125 =>
      match depth.reverse with
      | [] => (10, JSContext.nextJSCtx [125] js, [], used)
      | last :: tail =>
        if last - 1 < 0 then (13, js, tail.reverse, used)
        else (10, JSContext.nextJSCtx [125] js, ((last - 1) :: tail).reverse, used)
    | _ => (10, js, depth, used)

theorem tJS_ambiguousSlash :
    tJS 2 [] [47, 120] = (27, 0, [], 2) := rfl

theorem tJS_htmlComment :
    tJS 1 [] [60, 33, 45, 45] = (17, 1, [], 4) := rfl

theorem tJS_interpolationEnd :
    tJS 1 [0] [125] = (13, 1, [], 1) := rfl

end GoLean.Html.Template
