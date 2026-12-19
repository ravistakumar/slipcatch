package score

// Worse orders refused slips from the one whose message helps an agent least: J1 fails first,
// then not named or placed near the slip in the head, then S8 fails, then more bytes before the
// message, then a bigger message, then case and slip ID. worst.md and the table both use it.
func Worse(a, b Line) bool {
	ka := []bool{a.J1.Outcome == Fail, !a.PlacedInHead, a.S8.Outcome == Fail}
	kb := []bool{b.J1.Outcome == Fail, !b.PlacedInHead, b.S8.Outcome == Fail}
	for i := range ka {
		if ka[i] != kb[i] {
			return ka[i]
		}
	}
	if na, nb := NoiseBytes(a), NoiseBytes(b); na != nb {
		return na > nb
	}
	if a.S8.TotalBytes != b.S8.TotalBytes {
		return a.S8.TotalBytes > b.S8.TotalBytes
	}
	if a.Case != b.Case {
		return a.Case < b.Case
	}
	return slipID(a) < slipID(b)
}

// NoiseBytes returns the bytes before the message (S8), or the whole message when S8 found none.
func NoiseBytes(l Line) int {
	if l.S8.NoiseBytes == nil {
		return l.S8.TotalBytes
	}
	return *l.S8.NoiseBytes
}

func slipID(l Line) string {
	if l.Slip == nil {
		return ""
	}
	return l.Slip.ID
}
