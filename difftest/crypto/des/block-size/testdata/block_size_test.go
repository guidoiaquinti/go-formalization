package des

import "testing"

func TestGoLeanDESBlockSize(t *testing.T) {
	initialized := new(desCipher)
	initialized.generateSubkeys([]byte{0x13, 0x34, 0x57, 0x79, 0x9b, 0xbc, 0xdf, 0xf1})
	for _, profile := range []struct {
		name     string
		receiver *desCipher
	}{
		{"nil", nil},
		{"zero", new(desCipher)},
		{"initialized", initialized},
	} {
		if got := profile.receiver.BlockSize(); got != 8 {
			t.Errorf("%s receiver: block size %d, want 8", profile.name, got)
		}
	}

	triple := new(tripleDESCipher)
	triple.cipher1 = *initialized
	triple.cipher2.generateSubkeys([]byte{1, 2, 3, 4, 5, 6, 7, 8})
	triple.cipher3.generateSubkeys([]byte{8, 7, 6, 5, 4, 3, 2, 1})
	for _, profile := range []struct {
		name     string
		receiver *tripleDESCipher
	}{
		{"nil", nil},
		{"zero", new(tripleDESCipher)},
		{"initialized", triple},
	} {
		if got := profile.receiver.BlockSize(); got != 8 {
			t.Errorf("Triple DES %s receiver: block size %d, want 8", profile.name, got)
		}
	}
}
