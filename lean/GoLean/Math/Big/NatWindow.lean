namespace GoLean.Math.Big.NatWindow

structure Window where
  storage : Nat
  offset : Nat
  length : Nat
  capacity : Nat

/-- Go 1.27.0 math/big/nat.go:226–228. With ordinary two-index
    slicing, nonempty capacity windows share a base array exactly when
    their capacity endpoints have the same storage and offset. -/
def alias (x y : Window) : Bool :=
  x.capacity != 0 && y.capacity != 0 && x.storage == y.storage &&
    x.offset + x.capacity == y.offset + y.capacity

/-- Go 1.27.0 math/big/nat.go:429–431. -/
def same (x y : Window) : Bool :=
  x.length != 0 && x.length == y.length && x.storage == y.storage && x.offset == y.offset

theorem alias_empty_capacity (id start len : Nat) (y : Window) :
    alias ⟨id,start,len,0⟩ y = false := rfl

theorem alias_shifted_empty_view :
    alias ⟨1,0,0,3⟩ ⟨1,2,0,1⟩ = true := rfl

theorem same_empty_length (id start cap : Nat) (y : Window) :
    same ⟨id,start,0,cap⟩ y = false := rfl

theorem same_shifted_view :
    same ⟨1,0,1,3⟩ ⟨1,2,1,1⟩ = false := rfl

end GoLean.Math.Big.NatWindow
