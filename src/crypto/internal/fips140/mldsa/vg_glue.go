// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build amd64 && !purego

package mldsa

// This file connects the keys and operations of this package to the verified
// assembly of verified-garbage (vg_amd64.go, vg_amd64.s): private keys
// generated where it is available are kept in the form it takes, and it signs
// with them and verifies every signature.

import (
	"errors"
	"sync"
)

// vgPrivateKey is a private key prepared for the verified code's signing
// (MLDSA44PrepareSigningKeyAuto and the like), which begins with the FIPS 204
// encoding of the private key. Its size is ML-DSA-87's.
type vgPrivateKey struct {
	sk [28448]byte
}

// vgNewPrivateKey generates priv from seed with the verified code, and reports
// whether it did. It leaves priv.vg nil if it did not.
func vgNewPrivateKey(priv *PrivateKey, seed *[32]byte) bool {
	if testingOnlyRejectionReason != nil {
		// The test of the generic code's rejection paths signs with its keys.
		return false
	}
	priv.vg = new(vgPrivateKey)
	var ok bool
	switch priv.pub.p {
	case params44:
		ok = vgNewPrivateKey44(priv, seed)
	case params65:
		ok = vgNewPrivateKey65(priv, seed)
	case params87:
		ok = vgNewPrivateKey87(priv, seed)
	}
	if !ok {
		priv.vg = nil
		return false
	}
	priv.seed = *seed
	return true
}

// vgSign signs μ with priv with the verified code, if priv is in its form.
func vgSign(priv *PrivateKey, μ *[64]byte, random *[32]byte) ([]byte, bool) {
	if priv.vg == nil {
		return nil, false
	}
	switch priv.pub.p {
	case params44:
		return vgSign44(priv, μ, random), true
	case params65:
		return vgSign65(priv, μ, random), true
	default:
		return vgSign87(priv, μ, random), true
	}
}

// vgVerify verifies sig of μ with pub with the verified code.
func vgVerify(pub *PublicKey, μ *[64]byte, sig []byte) (error, bool) {
	if len(sig) != sigSize(pub.p) {
		return errInvalidSignatureLength, true
	}
	var ok bool
	switch pub.p {
	case params44:
		ok = vgVerify44(pub, μ, sig)
	case params65:
		ok = vgVerify65(pub, μ, sig)
	case params87:
		ok = vgVerify87(pub, μ, sig)
	default:
		return nil, false
	}
	if !ok {
		return errInvalidSignature, true
	}
	return nil, true
}

var errInvalidSignature = errors.New("mldsa: invalid signature")

// vgSemiExpandedBytes returns the FIPS 204 encoding of priv, if it is in the
// verified code's form.
func vgSemiExpandedBytes(priv *PrivateKey) ([]byte, bool) {
	if priv.vg == nil {
		return nil, false
	}
	b := make([]byte, semiExpandedPrivKeySize(priv.pub.p))
	copy(b, priv.vg.sk[:])
	return b, true
}

var vgScratch44 = sync.Pool{New: func() any { return new([9728]uint64) }}

func vgNewPrivateKey44(priv *PrivateKey, seed *[32]byte) bool {
	var sk [2560]byte
	scratch := vgScratch44.Get().(*[9728]uint64)
	defer vgScratch44.Put(scratch)
	r := MLDSA44KeygenAuto(seed, (*[1312]byte)(priv.pub.raw[:1312]), &sk, (*[5376]uint64)(scratch[:5376]))
	clear(scratch[:5376])
	if r != 1 {
		clear(sk[:])
		clear(priv.pub.raw[:])
		return false
	}
	var prepareScratch [128]uint64
	MLDSA44PrepareSigningKeyAuto(&sk, (*[14848]byte)(priv.vg.sk[:14848]), &prepareScratch)
	clear(prepareScratch[:])
	copy(priv.pub.tr[:], sk[64:128])
	clear(sk[:])
	return true
}

func vgSign44(priv *PrivateKey, μ *[64]byte, random *[32]byte) []byte {
	sig := make([]byte, SignatureSize44)
	scratch := vgScratch44.Get().(*[9728]uint64)
	defer vgScratch44.Put(scratch)
	r := MLDSA44SignPreparedAuto((*[14848]byte)(priv.vg.sk[:14848]), μ, random, (*[SignatureSize44]byte)(sig), scratch)
	clear(scratch[:])
	if r != 1 {
		panic("mldsa: internal error: signing reached its bound on iterations")
	}
	return sig
}

func vgVerify44(pub *PublicKey, μ *[64]byte, sig []byte) bool {
	scratch := vgScratch44.Get().(*[9728]uint64)
	defer vgScratch44.Put(scratch)
	// The scratch space holds only public values after verification.
	return MLDSA44VerifyAuto((*[PublicKeySize44]byte)(pub.raw[:PublicKeySize44]), μ, (*[SignatureSize44]byte)(sig), scratch) == 1
}

var vgScratch65 = sync.Pool{New: func() any { return new([12928]uint64) }}

func vgNewPrivateKey65(priv *PrivateKey, seed *[32]byte) bool {
	var sk [4032]byte
	scratch := vgScratch65.Get().(*[12928]uint64)
	defer vgScratch65.Put(scratch)
	r := MLDSA65KeygenAuto(seed, (*[1952]byte)(priv.pub.raw[:1952]), &sk, (*[7552]uint64)(scratch[:7552]))
	clear(scratch[:7552])
	if r != 1 {
		clear(sk[:])
		clear(priv.pub.raw[:])
		return false
	}
	var prepareScratch [128]uint64
	MLDSA65PrepareSigningKeyAuto(&sk, (*[21440]byte)(priv.vg.sk[:21440]), &prepareScratch)
	clear(prepareScratch[:])
	copy(priv.pub.tr[:], sk[64:128])
	clear(sk[:])
	return true
}

func vgSign65(priv *PrivateKey, μ *[64]byte, random *[32]byte) []byte {
	sig := make([]byte, SignatureSize65)
	scratch := vgScratch65.Get().(*[12928]uint64)
	defer vgScratch65.Put(scratch)
	r := MLDSA65SignPreparedAuto((*[21440]byte)(priv.vg.sk[:21440]), μ, random, (*[SignatureSize65]byte)(sig), scratch)
	clear(scratch[:])
	if r != 1 {
		panic("mldsa: internal error: signing reached its bound on iterations")
	}
	return sig
}

func vgVerify65(pub *PublicKey, μ *[64]byte, sig []byte) bool {
	scratch := vgScratch65.Get().(*[12928]uint64)
	defer vgScratch65.Put(scratch)
	// The scratch space holds only public values after verification.
	return MLDSA65VerifyAuto((*[PublicKeySize65]byte)(pub.raw[:PublicKeySize65]), μ, (*[SignatureSize65]byte)(sig), scratch) == 1
}

var vgScratch87 = sync.Pool{New: func() any { return new([18048]uint64) }}

func vgNewPrivateKey87(priv *PrivateKey, seed *[32]byte) bool {
	var sk [4896]byte
	scratch := vgScratch87.Get().(*[18048]uint64)
	defer vgScratch87.Put(scratch)
	r := MLDSA87KeygenAuto(seed, (*[2592]byte)(priv.pub.raw[:2592]), &sk, (*[11392]uint64)(scratch[:11392]))
	clear(scratch[:11392])
	if r != 1 {
		clear(sk[:])
		clear(priv.pub.raw[:])
		return false
	}
	var prepareScratch [128]uint64
	MLDSA87PrepareSigningKeyAuto(&sk, (*[28448]byte)(priv.vg.sk[:28448]), &prepareScratch)
	clear(prepareScratch[:])
	copy(priv.pub.tr[:], sk[64:128])
	clear(sk[:])
	return true
}

func vgSign87(priv *PrivateKey, μ *[64]byte, random *[32]byte) []byte {
	sig := make([]byte, SignatureSize87)
	scratch := vgScratch87.Get().(*[18048]uint64)
	defer vgScratch87.Put(scratch)
	r := MLDSA87SignPreparedAuto((*[28448]byte)(priv.vg.sk[:28448]), μ, random, (*[SignatureSize87]byte)(sig), scratch)
	clear(scratch[:])
	if r != 1 {
		panic("mldsa: internal error: signing reached its bound on iterations")
	}
	return sig
}

func vgVerify87(pub *PublicKey, μ *[64]byte, sig []byte) bool {
	scratch := vgScratch87.Get().(*[18048]uint64)
	defer vgScratch87.Put(scratch)
	// The scratch space holds only public values after verification.
	return MLDSA87VerifyAuto((*[PublicKeySize87]byte)(pub.raw[:PublicKeySize87]), μ, (*[SignatureSize87]byte)(sig), scratch) == 1
}
