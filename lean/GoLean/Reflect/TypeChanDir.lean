namespace GoLean.Reflect.TypeChanDir

inductive Direction where
  | receive
  | send
  | both

def Direction.code : Direction → Nat
  | .receive => 1
  | .send => 2
  | .both => 3

inductive Descriptor where
  | channel (direction : Direction)
  | other (name : String)

/-- Go 1.27.0, src/reflect/type.go:748–754. ChanDir checks the
type kind before returning the channel descriptor's direction. -/
def typeChanDir : Descriptor → Except String Nat
  | .channel direction => .ok direction.code
  | .other name => .error ("reflect: ChanDir of non-chan type " ++ name)

theorem typeChanDir_receive : typeChanDir (.channel .receive) = .ok 1 := rfl
theorem typeChanDir_send : typeChanDir (.channel .send) = .ok 2 := rfl
theorem typeChanDir_both : typeChanDir (.channel .both) = .ok 3 := rfl

theorem typeChanDir_nonchannel (name : String) :
    typeChanDir (.other name) = .error ("reflect: ChanDir of non-chan type " ++ name) := rfl

end GoLean.Reflect.TypeChanDir
