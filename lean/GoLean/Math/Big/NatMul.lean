import GoLean.Math.Big.NatStorage

namespace GoLean.Math.Big.NatMul

def pack (x : List (BitVec w)) : Nat :=
  x.foldr (fun low high => low.toNat + 2^w * high) 0

def words (w n value : Nat) : List (BitVec w) :=
  (List.range n).map (fun i => BitVec.ofNat w (value / 2^(w*i)))

private def products (w left : Nat) : List (BitVec w) → Nat
  | [] => 0
  | b :: rest => left * b.toNat + 2^w * products w left rest

/-- Go 1.27.0 math/big/natmul.go:151–160. Each right word
    contributes its product with the left vector at that word offset. -/
def basicMul (x y : List (BitVec w)) : List (BitVec w) :=
  words w (x.length + y.length) (products w (pack x) y)

private def square (w : Nat) : List (BitVec w) → Nat
  | [] => 0
  | a :: tail =>
    let base := 2^w
    let head := a.toNat
    head*head + 2*base*products w head tail + base*base*square w tail

/-- Go 1.27.0 math/big/natmul.go:113–134. Only one triangle of
    off-diagonal terms is computed and then doubled. -/
def basicSqr (x : List (BitVec w)) : List (BitVec w) :=
  if x.length < 12 then basicMul x x else words w (2*x.length) (square w x)

private def trimmed (r : NatStorageResult w) : NatStorageResult w :=
  {r with slice := (natNorm r.slice).slice}

private def empty (z : NatStorage w) : NatStorageResult w :=
  ⟨{z with length := 0},true⟩

private def resultStore (z : NatStorage w) (body : List (BitVec w))
    (detach : Bool) : NatStorageResult w :=
  let write := natSet (if detach then ⟨[],0,true⟩ else z) body
  trimmed {write with reused := !detach && write.reused}

/-- Go 1.27.0 math/big/natmul.go:137–146. -/
def mulAddWW (z : NatStorage w) (x : List (BitVec w)) (y carry : BitVec w) : NatStorageResult w :=
  if x.isEmpty || y == 0 then natSetWord z carry
  else resultStore z (words w (x.length+1) (pack x * y.toNat + carry.toNat)) false

/-- Go 1.27.0 math/big/natmul.go:16–65. Both multiplication
    algorithms compute the same product. The multiply path detaches
    destination storage shared with either multiword operand. -/
def natMul (z : NatStorage w) (x y : List (BitVec w)) (aliases : Bool) : NatStorageResult w :=
  match x, y with
  | [], _ | _, [] => empty z
  | [a], _ => mulAddWW z y a 0
  | _, [b] => mulAddWW z x b 0
  | _, _ =>
    let body := if min x.length y.length < 40 then basicMul x y
      else words w (x.length+y.length) (pack x*pack y)
    resultStore z body aliases

/-- Go 1.27.0 math/big/natmul.go:73–108. Karatsuba squaring and
    the smaller square paths share the same normalized result. -/
def natSqr (z : NatStorage w) (x : List (BitVec w)) (aliases : Bool) : NatStorageResult w :=
  match x with
  | [] => empty z
  | [a] => resultStore z (words w 2 (a.toNat*a.toNat)) false
  | _ =>
    let body := if x.length < 80 then basicSqr x else words w (2*x.length) (pack x*pack x)
    resultStore z body aliases

theorem natMul_zero (z : NatStorage w) (y : List (BitVec w)) (a : Bool) :
    natMul z [] y a = ⟨{z with length := 0},true⟩ := by cases y <;> rfl
theorem natSqr_zero (z : NatStorage w) (a : Bool) :
    natSqr z [] a = ⟨{z with length := 0},true⟩ := rfl
theorem mulAddWW_zero (z : NatStorage w) (x : List (BitVec w)) (r : BitVec w) :
    mulAddWW z x 0 r = natSetWord z r := by simp [mulAddWW]
theorem basicMul_carry : basicMul ([255] : List (BitVec 8)) [2] = [254,1] := rfl
theorem basicSqr_carry : basicSqr ([255] : List (BitVec 8)) = [1,254] := rfl

end GoLean.Math.Big.NatMul
