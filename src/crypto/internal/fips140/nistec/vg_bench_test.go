// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build (amd64 || arm64) && !purego

package nistec_test

import (
	"bytes"
	"crypto/ecdh"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/internal/fips140/nistec"
	"crypto/sha512"
	"testing"
)

// BenchmarkVG measures the verified functions as the Go glue calls them,
// one operation each, with the inputs of verified-garbage's own benchmarks
// (bench/benches/primitives/ec*_p{384,521}.rs) where they fix them: a
// private key of 0x42 bytes, a peer key from 0x24 bytes.
func BenchmarkVG(b *testing.B) {
	for _, c := range []struct {
		name  string
		size  int
		curve elliptic.Curve
		ecdh  ecdh.Curve
		base  func(d []byte)
		dh    func(d, peer []byte) ([]byte, error)
		ver   func(pub, hash, r, s []byte) (bool, bool)
	}{
		{"P384", 48, elliptic.P384(), ecdh.P384(),
			func(d []byte) { nistec.NewP384Point().ScalarBaseMult(d) },
			nistec.P384ECDHAsm, nistec.P384VerifyAsm},
		{"P521", 66, elliptic.P521(), ecdh.P521(),
			func(d []byte) { nistec.NewP521Point().ScalarBaseMult(d) },
			nistec.P521ECDHAsm, nistec.P521VerifyAsm},
	} {
		d := bytes.Repeat([]byte{0x42}, c.size)
		e := bytes.Repeat([]byte{0x24}, c.size)
		if c.size == 66 {
			d[0], e[0] = 0, 0
		}
		peerKey, err := c.ecdh.NewPrivateKey(e)
		if err != nil {
			b.Fatal(err)
		}
		peer := peerKey.PublicKey().Bytes()
		b.Run("PublicKey/"+c.name, func(b *testing.B) {
			for b.Loop() {
				c.base(d)
			}
		})
		b.Run("ECDH/"+c.name, func(b *testing.B) {
			for b.Loop() {
				if _, err := c.dh(d, peer); err != nil {
					b.Fatal(err)
				}
			}
		})
		priv, err := ecdsa.ParseRawPrivateKey(c.curve, d)
		if err != nil {
			b.Fatal(err)
		}
		pub, err := priv.PublicKey.Bytes()
		if err != nil {
			b.Fatal(err)
		}
		h := sha512.Sum512([]byte("testing"))
		// SHA-384's length for P-384, SHA-512's for P-521, as in the Rust
		// benchmarks.
		hash := h[:min(c.size, len(h))]
		r, s, err := ecdsa.Sign(nil, priv, hash)
		if err != nil {
			b.Fatal(err)
		}
		rb, sb := r.FillBytes(make([]byte, c.size)), s.FillBytes(make([]byte, c.size))
		b.Run("Verify/"+c.name, func(b *testing.B) {
			for b.Loop() {
				if valid, _ := c.ver(pub, hash, rb, sb); !valid {
					b.Fatal("did not verify")
				}
			}
		})
	}
}
