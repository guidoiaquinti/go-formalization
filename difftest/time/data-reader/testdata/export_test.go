package time

type GoLeanReaderObs struct {
	Return, Remaining []byte
	Failed, Panic, OK bool
	Number            uint64
}

func goLeanRead(d dataIO, n int) (obs GoLeanReaderObs) {
	defer func() {
		obs.Panic = recover() != nil
		obs.Remaining, obs.Failed = d.p, d.error
	}()
	obs.Return = d.read(n)
	return
}

func GoLeanDataReader(raw []byte, n int, sticky bool) ([5]GoLeanReaderObs, int, int, string, string) {
	before := dataIO{p: raw, error: sticky}
	r := goLeanRead(before, n)
	if len(r.Return) > 0 && &r.Return[0] != &raw[0] {
		panic("read returned a copy")
	}
	rstate := before
	rest := rstate.rest()
	if len(rest) > 0 && &rest[0] != &raw[0] {
		panic("rest returned a copy")
	}
	d4 := before
	n4, ok4 := d4.big4()
	d8 := before
	n8, ok8 := d8.big8()
	d1 := before
	n1, ok1 := d1.byte()
	return [5]GoLeanReaderObs{r, {Return: rest, Remaining: rstate.p, Failed: rstate.error},
		{Remaining: d4.p, Failed: d4.error, OK: ok4, Number: uint64(n4)},
		{Remaining: d8.p, Failed: d8.error, OK: ok8, Number: n8},
		{Remaining: d1.p, Failed: d1.error, OK: ok1, Number: uint64(n1)}}, get2(raw), get4(raw), byteString(raw), fileSizeError(string(raw)).Error()
}
