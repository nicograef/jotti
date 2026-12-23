package dsfinvkpruefung

import (
	"errors"
	"math/big"
)

// kurve is a short Weierstrass curve y² = x³ + ax + b over a prime field. The standard library has no
// Brainpool curves; this verification handles public values only, so it need not run in constant time.
type kurve struct {
	name           string
	p, a, b, n     *big.Int
	gx, gy         *big.Int
	koordinatBytes int
}

// punkt is an affine point; the point at infinity has nil coordinates.
type punkt struct {
	x, y *big.Int
}

// The curves of BSI TR-03116-5: P-256 and P-384 (FIPS 186-4), Brainpool (RFC 5639).
var kurven = []kurve{
	neueKurve("P-256", 32,
		"ffffffff00000001000000000000000000000000ffffffffffffffffffffffff",
		"ffffffff00000001000000000000000000000000fffffffffffffffffffffffc",
		"5ac635d8aa3a93e7b3ebbd55769886bc651d06b0cc53b0f63bce3c3e27d2604b",
		"ffffffff00000000ffffffffffffffffbce6faada7179e84f3b9cac2fc632551",
		"6b17d1f2e12c4247f8bce6e563a440f277037d812deb33a0f4a13945d898c296",
		"4fe342e2fe1a7f9b8ee7eb4a7c0f9e162bce33576b315ececbb6406837bf51f5"),
	neueKurve("P-384", 48,
		"fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffeffffffff0000000000000000ffffffff",
		"fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffeffffffff0000000000000000fffffffc",
		"b3312fa7e23ee7e4988e056be3f82d19181d9c6efe8141120314088f5013875ac656398d8a2ed19d2a85c8edd3ec2aef",
		"ffffffffffffffffffffffffffffffffffffffffffffffffc7634d81f4372ddf581a0db248b0a77aecec196accc52973",
		"aa87ca22be8b05378eb1c71ef320ad746e1d3b628ba79b9859f741e082542a385502f25dbf55296c3a545e3872760ab7",
		"3617de4a96262c6f5d9e98bf9292dc29f8f41dbd289a147ce9da3113b5f0b8c00a60b1ce1d7e819d7a431d7c90ea0e5f"),
	neueKurve("brainpoolP256r1", 32,
		"a9fb57dba1eea9bc3e660a909d838d726e3bf623d52620282013481d1f6e5377",
		"7d5a0975fc2c3057eef67530417affe7fb8055c126dc5c6ce94a4b44f330b5d9",
		"26dc5c6ce94a4b44f330b5d9bbd77cbf958416295cf7e1ce6bccdc18ff8c07b6",
		"a9fb57dba1eea9bc3e660a909d838d718c397aa3b561a6f7901e0e82974856a7",
		"8bd2aeb9cb7e57cb2c4b482ffc81b7afb9de27e1e3bd23c23a4453bd9ace3262",
		"547ef835c3dac4fd97f8461a14611dc9c27745132ded8e545c1d54c72f046997"),
	neueKurve("brainpoolP384r1", 48,
		"8cb91e82a3386d280f5d6f7e50e641df152f7109ed5456b412b1da197fb71123acd3a729901d1a71874700133107ec53",
		"7bc382c63d8c150c3c72080ace05afa0c2bea28e4fb22787139165efba91f90f8aa5814a503ad4eb04a8c7dd22ce2826",
		"04a8c7dd22ce28268b39b55416f0447c2fb77de107dcd2a62e880ea53eeb62d57cb4390295dbc9943ab78696fa504c11",
		"8cb91e82a3386d280f5d6f7e50e641df152f7109ed5456b31f166e6cac0425a7cf3ab6af6b7fc3103b883202e9046565",
		"1d1c64f068cf45ffa2a63a81b7c13f6b8847a3e77ef14fe3db7fcafe0cbd10e8e826e03436d646aaef87b2e247d4af1e",
		"8abe1d7520f9c2a45cb1eb8e95cfd55262b70b29feec5864e19c054ff99129280e4646217791811142820341263c5315"),
}

func neueKurve(name string, koordinatBytes int, p, a, b, n, gx, gy string) kurve {
	return kurve{name: name, koordinatBytes: koordinatBytes, p: hexZahl(p), a: hexZahl(a), b: hexZahl(b), n: hexZahl(n), gx: hexZahl(gx), gy: hexZahl(gy)}
}

func hexZahl(s string) *big.Int {
	z, ok := new(big.Int).SetString(s, 16)
	if !ok {
		panic("ungültige Kurvenkonstante " + s)
	}
	return z
}

var errKeineKurve = errors.New("öffentlicher Schlüssel liegt auf keiner der Kurven P-256, P-384, brainpoolP256r1, brainpoolP384r1")

// findeKurve reads an uncompressed point (04‖x‖y) and returns the curve it lies on.
func findeKurve(schluessel []byte) (*kurve, punkt, error) {
	if len(schluessel) == 0 || schluessel[0] != 4 {
		return nil, punkt{}, errKeineKurve
	}
	for i := range kurven {
		k := &kurven[i]
		if len(schluessel) != 1+2*k.koordinatBytes {
			continue
		}
		q := punkt{
			x: new(big.Int).SetBytes(schluessel[1 : 1+k.koordinatBytes]),
			y: new(big.Int).SetBytes(schluessel[1+k.koordinatBytes:]),
		}
		if k.enthaelt(q) {
			return k, q, nil
		}
	}
	return nil, punkt{}, errKeineKurve
}

func (k *kurve) enthaelt(q punkt) bool {
	if q.x.Cmp(k.p) >= 0 || q.y.Cmp(k.p) >= 0 {
		return false
	}
	links := new(big.Int).Mul(q.y, q.y)
	rechts := new(big.Int).Mul(q.x, q.x)
	rechts.Add(rechts, k.a).Mul(rechts, q.x).Add(rechts, k.b)
	return links.Sub(links, rechts).Mod(links, k.p).Sign() == 0
}

func (k *kurve) addiere(u, v punkt) punkt {
	if u.x == nil {
		return v
	}
	if v.x == nil {
		return u
	}
	var zaehler, nenner *big.Int
	if u.x.Cmp(v.x) == 0 {
		if u.y.Cmp(v.y) != 0 || u.y.Sign() == 0 {
			return punkt{}
		}
		zaehler = new(big.Int).Mul(u.x, u.x)
		zaehler.Mul(zaehler, big.NewInt(3)).Add(zaehler, k.a)
		nenner = new(big.Int).Lsh(u.y, 1)
	} else {
		zaehler = new(big.Int).Sub(v.y, u.y)
		nenner = new(big.Int).Sub(v.x, u.x)
	}
	nenner.Mod(nenner, k.p).ModInverse(nenner, k.p)
	steigung := zaehler.Mul(zaehler, nenner)
	steigung.Mod(steigung, k.p)

	x := new(big.Int).Mul(steigung, steigung)
	x.Sub(x, u.x).Sub(x, v.x).Mod(x, k.p)
	y := new(big.Int).Sub(u.x, x)
	y.Mul(y, steigung).Sub(y, u.y).Mod(y, k.p)
	return punkt{x: x, y: y}
}

func (k *kurve) multipliziere(q punkt, faktor *big.Int) punkt {
	var summe punkt
	for i := faktor.BitLen() - 1; i >= 0; i-- {
		summe = k.addiere(summe, summe)
		if faktor.Bit(i) == 1 {
			summe = k.addiere(summe, q)
		}
	}
	return summe
}

// verifiziere is the ECDSA verification of FIPS 186-4, section 6.4.2.
func (k *kurve) verifiziere(q punkt, hash []byte, r, s *big.Int) bool {
	if r.Sign() <= 0 || s.Sign() <= 0 || r.Cmp(k.n) >= 0 || s.Cmp(k.n) >= 0 {
		return false
	}
	e := new(big.Int).SetBytes(hash)
	if ueberhang := len(hash)*8 - k.n.BitLen(); ueberhang > 0 {
		e.Rsh(e, uint(ueberhang))
	}
	w := new(big.Int).ModInverse(s, k.n)
	u1 := new(big.Int).Mul(e, w)
	u2 := new(big.Int).Mul(r, w)
	summe := k.addiere(
		k.multipliziere(punkt{x: k.gx, y: k.gy}, u1.Mod(u1, k.n)),
		k.multipliziere(q, u2.Mod(u2, k.n)),
	)
	if summe.x == nil {
		return false
	}
	return summe.x.Mod(summe.x, k.n).Cmp(r) == 0
}
