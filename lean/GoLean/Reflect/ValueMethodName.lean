namespace GoLean.Reflect.ValueMethodName

def isValueMethod (name : String) : Bool :=
  let receiver := "reflect.Value.".toList
  let chars := name.toList
  if chars.take receiver.length != receiver then false else
    match chars.drop receiver.length with
    | [] => false
    | c :: _ => 'A'.toNat ≤ c.toNat && c.toNat ≤ 'Z'.toNat

/-- Go 1.27.0, src/reflect/value.go:187–205. Inspect the first five
native frames in the no-inline call paths and return the first eligible
reflect.Value method or the fallback diagnostic name. -/
def valueMethodName (frames : List String) : String :=
  ((frames.take 5).find? isValueMethod).getD "unknown method"

theorem valueMethodName_first (name : String) (tail : List String)
    (selected : isValueMethod name = true) :
    valueMethodName (name :: tail) = name := by
  simp [valueMethodName, selected]

theorem valueMethodName_fifth (a b c d name : String) (tail : List String)
    (ha : isValueMethod a = false) (hb : isValueMethod b = false)
    (hc : isValueMethod c = false) (hd : isValueMethod d = false)
    (good : isValueMethod name = true) :
    valueMethodName (a :: b :: c :: d :: name :: tail) = name := by
  simp [valueMethodName, ha, hb, hc, hd, good]

theorem valueMethodName_cutoff (a b c d e : String) (tail : List String)
    (ha : isValueMethod a = false) (hb : isValueMethod b = false)
    (hc : isValueMethod c = false) (hd : isValueMethod d = false)
    (he : isValueMethod e = false) :
    valueMethodName (a :: b :: c :: d :: e :: tail) = "unknown method" := by
  simp [valueMethodName, ha, hb, hc, hd, he]

theorem valueMethodName_ascii :
    valueMethodName ["reflect.Value.Étage", "reflect.Value.golean", "reflect.Valuer.Other",
      "reflect.Value.", "reflect.Value.ZGoLean"] = "reflect.Value.ZGoLean" := rfl

end GoLean.Reflect.ValueMethodName
