namespace GoLean.Go.Types.MethodSetViews

/-- Method-set entries store a precomputed Go Id and selection rendering. -/
structure Method where
  id : Nat
  key : String
  text : String

def len (s : List Method) : Nat := s.length

def atIndex (s : List Method) (i : Int) : Option Method :=
  if i < 0 then none else s[i.toNat]?

private def lowerBound (s : List Method) (key : String) : Nat → Nat → Nat → Nat
  | 0, lo, _ => lo
  | fuel + 1, lo, hi =>
    if lo < hi then
      let mid := (lo + hi) / 2
      match s[mid]? with
      | some m =>
        if m.key < key then lowerBound s key fuel (mid + 1) hi
        else lowerBound s key fuel lo mid
      | none => lo
    else lo

/-- The pinned sort.Search lower-bound loop followed by exact Id equality. -/
def lookup (s : List Method) (key : String) : Option Method :=
  if s.isEmpty then none else do
    let method ← s[lowerBound s key s.length 0 s.length]?
    if method.key == key then some method else none

/-- Callback rejects its first item at index stop, or accepts every item if no stop occurs. -/
def methods (s : List Method) (stop : Nat) : List Method := s.take (stop + 1)

def methodString (s : List Method) : String :=
  if s.isEmpty then "MethodSet {}"
  else "MethodSet {\n" ++ String.join (s.map fun m => "\t" ++ m.text ++ "\n") ++ "}\n"

theorem len_cons (m : Method) (s : List Method) : len (m :: s) = len s + 1 := rfl
theorem at_negative (s : List Method) : atIndex s (-1) = none := rfl
theorem at_first (m : Method) (s : List Method) : atIndex (m :: s) 0 = some m := rfl
theorem lookup_example :
    (lookup [⟨1, "M", ""⟩, ⟨2, "a.a", ""⟩, ⟨3, "b.a", ""⟩] "b.a").map Method.id = some 3 := by decide
theorem lookup_miss :
    (lookup [⟨1, "M", ""⟩, ⟨2, "a.a", ""⟩, ⟨3, "b.a", ""⟩] "a.b").map Method.id = none := by decide

theorem methods_stop (m : Method) (s : List Method) : methods (m :: s) 0 = [m] := rfl
theorem methodString_one (m : Method) :
    methodString [m] = "MethodSet {\n" ++ ("\t" ++ (m.text ++ "\n}\n")) := by simp [methodString, String.append_assoc]

end GoLean.Go.Types.MethodSetViews
