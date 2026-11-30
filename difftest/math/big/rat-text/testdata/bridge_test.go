package big

func GoLeanRatMarshal(x *Rat, buf []byte) []byte { return x.marshal(buf) }
func GoLeanRatRefs(x *Rat) (*Int, *Int)          { return &x.a, &x.b }
