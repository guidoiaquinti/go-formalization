namespace GoLean.Reflect

structure MadeFloat32 where
  word : BitVec 32
  target : Nat
  flags : Nat

/-- Go 1.27.0 reflect/value.go:3541–3546. Store the binary32 word
unchanged in the exact requested float32 type. The result combines
the normalized permission, indirect storage, and the Float32 kind. -/
def makeFloat32 (readOnly : Bool) (word : BitVec 32) (target : Nat) : MadeFloat32 :=
  let permission := if readOnly then 32 else 0
  ⟨word, target, permission ||| 128 ||| 13⟩

theorem makeFloat32_result (readOnly : Bool) (word : BitVec 32) (target : Nat) :
    makeFloat32 readOnly word target = ⟨word, target, if readOnly then 173 else 141⟩ := by
  cases readOnly <;> rfl

end GoLean.Reflect
