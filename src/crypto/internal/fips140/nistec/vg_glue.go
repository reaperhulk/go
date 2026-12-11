// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build (amd64 || arm64) && !purego

// The P-384 and P-521 operations below run formally verified x86-64 and
// AArch64 code from verified-garbage, through the dispatchers (…Auto) of
// vg_amd64.go and vg_arm64.go, which its lean/Emit.lean generates. Each
// returns false where that code rejects its input, and the caller then falls
// back to the generic Go implementation, which returns the same result or
// error it always has.

package nistec

import "errors"

// p224ScalarBaseMultAsm has no assembly implementation.
func p224ScalarBaseMultAsm(p *P224Point, scalar []byte) bool { return false }

// p384PublicKeyAsm writes the uncompressed encoding of scalar * G to out if
// scalar is in [1, n-1], and reports whether it did. Only whether scalar is
// in that range affects timing.
func p384PublicKeyAsm(out *[1 + 2*p384ElementLength]byte, scalar []byte) bool {
	var scratch [1024]uint64
	ok := ECP384PublicKeyAuto(out, (*[p384ElementLength]byte)(scalar), &scratch) == 1
	clear(scratch[:])
	return ok
}

// P384PublicKeyAsm returns the uncompressed encoding of d * G, if d is a
// P-384 scalar in [1, n-1]; otherwise false, and the caller then uses the
// generic code. It saves a caller that needs only the encoding the inversion
// that ScalarBaseMult's point would take to encode (Bytes).
func P384PublicKeyAsm(d []byte) ([]byte, bool) {
	if len(d) != p384ElementLength {
		return nil, false
	}
	out := make([]byte, 1+2*p384ElementLength)
	if !p384PublicKeyAsm((*[1 + 2*p384ElementLength]byte)(out), d) {
		return nil, false
	}
	return out, true
}

// p384ScalarBaseMultAsm sets p = scalar * G if scalar is in [1, n-1], and
// reports whether it did. Only whether scalar is in that range affects timing.
func p384ScalarBaseMultAsm(p *P384Point, scalar []byte) bool {
	var out [1 + 2*p384ElementLength]byte
	if !p384PublicKeyAsm(&out, scalar) {
		return false
	}
	if _, err := p.x.SetBytes(out[1 : 1+p384ElementLength]); err != nil {
		panic("nistec: internal error: invalid P-384 public key from ECP384PublicKeyAuto")
	}
	if _, err := p.y.SetBytes(out[1+p384ElementLength:]); err != nil {
		panic("nistec: internal error: invalid P-384 public key from ECP384PublicKeyAuto")
	}
	p.z.One()
	return true
}

// p521PublicKeyAsm is p384PublicKeyAsm for P-521.
func p521PublicKeyAsm(out *[1 + 2*p521ElementLength]byte, scalar []byte) bool {
	// A scalar whose first byte is above 1 is at least 2^521 > n, which the
	// verified code would reject after running in full: leave it to the
	// generic code at once. Whether the scalar is in range is what the
	// fallback reveals anyway.
	if scalar[0] > 1 {
		return false
	}
	var scratch [1024]uint64
	ok := ECP521PublicKeyAuto(out, (*[p521ElementLength]byte)(scalar), &scratch) == 1
	clear(scratch[:])
	return ok
}

// P521PublicKeyAsm is P384PublicKeyAsm for P-521.
func P521PublicKeyAsm(d []byte) ([]byte, bool) {
	if len(d) != p521ElementLength {
		return nil, false
	}
	out := make([]byte, 1+2*p521ElementLength)
	if !p521PublicKeyAsm((*[1 + 2*p521ElementLength]byte)(out), d) {
		return nil, false
	}
	return out, true
}

// p521ScalarBaseMultAsm is p384ScalarBaseMultAsm for P-521.
func p521ScalarBaseMultAsm(p *P521Point, scalar []byte) bool {
	var out [1 + 2*p521ElementLength]byte
	if !p521PublicKeyAsm(&out, scalar) {
		return false
	}
	if _, err := p.x.SetBytes(out[1 : 1+p521ElementLength]); err != nil {
		panic("nistec: internal error: invalid P-521 public key from ECP521PublicKeyAuto")
	}
	if _, err := p.y.SetBytes(out[1+p521ElementLength:]); err != nil {
		panic("nistec: internal error: invalid P-521 public key from ECP521PublicKeyAuto")
	}
	p.z.One()
	return true
}

var errNoAsm = errors.New("nistec: no assembly implementation")

// P384ECDHAsm computes the x-coordinate of d * peer (SP 800-56A §5.7.1.2),
// validating peer, an uncompressed P-384 point, as SetBytes does. It returns
// an error if it has no implementation, if peer or d is invalid, or if the
// result is the point at infinity; the caller then uses the generic code,
// which returns that error. Only peer affects timing.
func P384ECDHAsm(d, peer []byte) ([]byte, error) {
	if len(d) != p384ElementLength || len(peer) != 1+2*p384ElementLength {
		return nil, errNoAsm
	}
	out := make([]byte, p384ElementLength)
	var scratch [1024]uint64
	r := ECDHP384Auto((*[p384ElementLength]byte)(out), (*[p384ElementLength]byte)(d),
		(*[1 + 2*p384ElementLength]byte)(peer), &scratch)
	clear(scratch[:])
	if r != 1 {
		return nil, errNoAsm
	}
	return out, nil
}

// P521ECDHAsm is P384ECDHAsm for P-521.
func P521ECDHAsm(d, peer []byte) ([]byte, error) {
	if len(d) != p521ElementLength || len(peer) != 1+2*p521ElementLength {
		return nil, errNoAsm
	}
	out := make([]byte, p521ElementLength)
	var scratch [2048]uint64
	r := ECDHP521Auto((*[p521ElementLength]byte)(out), (*[p521ElementLength]byte)(d),
		(*[1 + 2*p521ElementLength]byte)(peer), &scratch)
	clear(scratch[:])
	if r != 1 {
		return nil, errNoAsm
	}
	return out, nil
}

// P384VerifyAsm reports whether the ECDSA signature (r, s) of hash verifies
// with the uncompressed P-384 public key pub (FIPS 186-5 §6.4.2), with hash
// truncated as in bits2int, rejecting an invalid public key and r or s not in
// [1, n-1] as the generic code does; and ok, whether it ran. If ok is false,
// the caller uses the generic code.
func P384VerifyAsm(pub, hash, r, s []byte) (valid, ok bool) {
	if len(pub) != 1+2*p384ElementLength || len(r) > p384ElementLength || len(s) > p384ElementLength {
		return false, false
	}
	var sig [2 * p384ElementLength]byte
	copy(sig[p384ElementLength-len(r):p384ElementLength], r)
	copy(sig[2*p384ElementLength-len(s):], s)
	var scratch [1024]uint64
	return ECDSAP384VerifyAuto((*[1 + 2*p384ElementLength]byte)(pub), hash, &sig, &scratch) == 1, true
}

// P521VerifyAsm is P384VerifyAsm for P-521.
func P521VerifyAsm(pub, hash, r, s []byte) (valid, ok bool) {
	if len(pub) != 1+2*p521ElementLength || len(r) > p521ElementLength || len(s) > p521ElementLength {
		return false, false
	}
	var sig [2 * p521ElementLength]byte
	copy(sig[p521ElementLength-len(r):p521ElementLength], r)
	copy(sig[2*p521ElementLength-len(s):], s)
	var scratch [2048]uint64
	return ECDSAP521VerifyAuto((*[1 + 2*p521ElementLength]byte)(pub), hash, &sig, &scratch) == 1, true
}
