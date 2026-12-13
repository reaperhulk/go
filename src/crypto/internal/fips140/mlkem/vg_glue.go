// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build amd64 && !purego

package mlkem

// This file connects the keys and operations of this package to the verified
// assembly of verified-garbage (vg_amd64.go, vg_amd64.s): keys generated or
// parsed where it is available are kept in the form it takes, and run by it.

import (
	"crypto/internal/fips140/sha3"
	"errors"
	"sync"
)

// vgDecapsulationKey768 is a decapsulation key in the form the verified code
// takes: the FIPS 203 decapsulation key, then the matrix Â, then a flag
// (MLKEM768KeygenMatrixAuto).
type vgDecapsulationKey768 struct {
	dk [vgDecapsulationKeySize768]byte
}

// vgEncapsulationKey768 is an encoded encapsulation key that passed the
// modulus check, as the verified code takes it.
type vgEncapsulationKey768 struct {
	ek [EncapsulationKeySize768]byte
}

const (
	vgDecapsulationKeySize768 = 7016
	vgScratchSize768          = 4096
)

// vgScratch768 holds working space for the verified code, which returns it
// unchanged or zero, so that it holds no secret between uses.
var vgScratch768 = sync.Pool{New: func() any { return new([vgScratchSize768]uint64) }}

// vgKemKeyGen768 generates dk from d and z with the verified code, and reports
// whether it did. It leaves dk.vg nil if it did not.
func vgKemKeyGen768(dk *DecapsulationKey768, d, z *[32]byte) bool {
	var seed [SeedSize]byte
	copy(seed[:32], d[:])
	copy(seed[32:], z[:])
	var ek [EncapsulationKeySize768]byte
	dk.vg = new(vgDecapsulationKey768)
	scratch := vgScratch768.Get().(*[vgScratchSize768]uint64)
	// The flag at the end of dk.vg.dk, zero in a new key, must be zero.
	r := MLKEM768KeygenMatrixAuto(&seed, &ek, &dk.vg.dk, scratch)
	vgScratch768.Put(scratch)
	clear(seed[:])
	if r != 1 {
		// A SampleNTT reached its bound (probability below 2⁻²⁶¹): the
		// generic code, which has none, generates the key instead.
		clear(dk.vg.dk[:])
		dk.vg = nil
		return false
	}
	dk.d = *d
	dk.z = *z
	copy(dk.ρ[:], ek[EncapsulationKeySize768-32:])
	copy(dk.h[:], dk.vg.dk[decapsulationKeySize768-64:])
	return true
}

// vgExpandedBytes768 returns the FIPS 203 encoding of dk, if the verified code
// generated it.
func vgExpandedBytes768(dk *DecapsulationKey768) ([]byte, bool) {
	if dk.vg == nil {
		return nil, false
	}
	b := make([]byte, decapsulationKeySize768)
	copy(b, dk.vg.dk[:])
	return b, true
}

// vgEncapsulationKeyOf768 returns the encapsulation key of dk, if the verified
// code generated dk, and nil otherwise.
func vgEncapsulationKeyOf768(dk *DecapsulationKey768) *EncapsulationKey768 {
	if dk.vg == nil {
		return nil
	}
	e := new(struct {
		EncapsulationKey768
		vg vgEncapsulationKey768
	})
	ek := &e.EncapsulationKey768
	ek.ρ, ek.h, ek.vg = dk.ρ, dk.h, &e.vg
	copy(ek.vg.ek[:], dk.vg.dk[decapsulationKeySize768-EncapsulationKeySize768-64:])
	return ek
}

// vgEncapsulationKeyBytes768 appends the encoding of ek to b, if ek is in the
// verified code's form.
func vgEncapsulationKeyBytes768(ek *EncapsulationKey768, b []byte) ([]byte, bool) {
	if ek.vg == nil {
		return b, false
	}
	return append(b, ek.vg.ek[:]...), true
}

// vgNewEncapsulationKey768 parses an encapsulation key into the verified code's
// form, checking its encoding (FIPS 203, Section 7.2) with it.
func vgNewEncapsulationKey768(b []byte) (*EncapsulationKey768, error, bool) {
	if len(b) != EncapsulationKeySize768 {
		return nil, errors.New("mlkem: invalid encapsulation key length"), true
	}
	e := new(struct {
		EncapsulationKey768
		vg vgEncapsulationKey768
	})
	ek := &e.EncapsulationKey768
	ek.vg = &e.vg
	copy(ek.vg.ek[:], b)
	if MLKEM768CheckEkAuto(&ek.vg.ek) != 1 {
		return nil, errors.New("mlkem: invalid polynomial encoding"), true
	}
	h := sha3.New256()
	h.Write(b)
	h.Sum(ek.h[:0])
	copy(ek.ρ[:], b[EncapsulationKeySize768-32:])
	return ek, nil, true
}

// vgKemEncaps768 runs ML-KEM.Encaps_internal with the verified code, if ek is
// in its form, writing the ciphertext to cc.
func vgKemEncaps768(cc *[CiphertextSize768]byte, ek *EncapsulationKey768, m *[messageSize]byte) ([]byte, bool) {
	if ek.vg == nil {
		return nil, false
	}
	K := make([]byte, SharedKeySize)
	scratch := vgScratch768.Get().(*[vgScratchSize768]uint64)
	r := MLKEM768EncapsHAuto(&ek.vg.ek, &ek.h, m, (*[SharedKeySize]byte)(K), cc, scratch)
	vgScratch768.Put(scratch)
	if r != 1 {
		panic("mlkem: internal error: SampleNTT reached its bound")
	}
	return K, true
}

// vgKemDecaps768 runs ML-KEM.Decaps_internal with the verified code, if the
// verified code generated dk.
func vgKemDecaps768(dk *DecapsulationKey768, c *[CiphertextSize768]byte) ([]byte, bool) {
	if dk.vg == nil {
		return nil, false
	}
	K := make([]byte, SharedKeySize)
	scratch := vgScratch768.Get().(*[vgScratchSize768]uint64)
	r := MLKEM768DecapsMatrixAuto(&dk.vg.dk, c, (*[SharedKeySize]byte)(K), scratch)
	vgScratch768.Put(scratch)
	if r != 1 {
		panic("mlkem: internal error: SampleNTT reached its bound")
	}
	return K, true
}

// vgDecapsulationKey1024 is a decapsulation key in the form the verified code
// takes: the FIPS 203 decapsulation key, then the matrix Â, then a flag
// (MLKEM1024KeygenMatrixAuto).
type vgDecapsulationKey1024 struct {
	dk [vgDecapsulationKeySize1024]byte
}

// vgEncapsulationKey1024 is an encoded encapsulation key that passed the
// modulus check, as the verified code takes it.
type vgEncapsulationKey1024 struct {
	ek [EncapsulationKeySize1024]byte
}

const (
	vgDecapsulationKeySize1024 = 11368
	vgScratchSize1024          = 6144
)

// vgScratch1024 holds working space for the verified code, which returns it
// unchanged or zero, so that it holds no secret between uses.
var vgScratch1024 = sync.Pool{New: func() any { return new([vgScratchSize1024]uint64) }}

// vgKemKeyGen1024 generates dk from d and z with the verified code, and reports
// whether it did. It leaves dk.vg nil if it did not.
func vgKemKeyGen1024(dk *DecapsulationKey1024, d, z *[32]byte) bool {
	var seed [SeedSize]byte
	copy(seed[:32], d[:])
	copy(seed[32:], z[:])
	var ek [EncapsulationKeySize1024]byte
	dk.vg = new(vgDecapsulationKey1024)
	scratch := vgScratch1024.Get().(*[vgScratchSize1024]uint64)
	// The flag at the end of dk.vg.dk, zero in a new key, must be zero.
	r := MLKEM1024KeygenMatrixAuto(&seed, &ek, &dk.vg.dk, scratch)
	vgScratch1024.Put(scratch)
	clear(seed[:])
	if r != 1 {
		// A SampleNTT reached its bound (probability below 2⁻²⁶¹): the
		// generic code, which has none, generates the key instead.
		clear(dk.vg.dk[:])
		dk.vg = nil
		return false
	}
	dk.d = *d
	dk.z = *z
	copy(dk.ρ[:], ek[EncapsulationKeySize1024-32:])
	copy(dk.h[:], dk.vg.dk[decapsulationKeySize1024-64:])
	return true
}

// vgExpandedBytes1024 returns the FIPS 203 encoding of dk, if the verified code
// generated it.
func vgExpandedBytes1024(dk *DecapsulationKey1024) ([]byte, bool) {
	if dk.vg == nil {
		return nil, false
	}
	b := make([]byte, decapsulationKeySize1024)
	copy(b, dk.vg.dk[:])
	return b, true
}

// vgEncapsulationKeyOf1024 returns the encapsulation key of dk, if the verified
// code generated dk, and nil otherwise.
func vgEncapsulationKeyOf1024(dk *DecapsulationKey1024) *EncapsulationKey1024 {
	if dk.vg == nil {
		return nil
	}
	e := new(struct {
		EncapsulationKey1024
		vg vgEncapsulationKey1024
	})
	ek := &e.EncapsulationKey1024
	ek.ρ, ek.h, ek.vg = dk.ρ, dk.h, &e.vg
	copy(ek.vg.ek[:], dk.vg.dk[decapsulationKeySize1024-EncapsulationKeySize1024-64:])
	return ek
}

// vgEncapsulationKeyBytes1024 appends the encoding of ek to b, if ek is in the
// verified code's form.
func vgEncapsulationKeyBytes1024(ek *EncapsulationKey1024, b []byte) ([]byte, bool) {
	if ek.vg == nil {
		return b, false
	}
	return append(b, ek.vg.ek[:]...), true
}

// vgNewEncapsulationKey1024 parses an encapsulation key into the verified code's
// form, checking its encoding (FIPS 203, Section 7.2) with it.
func vgNewEncapsulationKey1024(b []byte) (*EncapsulationKey1024, error, bool) {
	if len(b) != EncapsulationKeySize1024 {
		return nil, errors.New("mlkem: invalid encapsulation key length"), true
	}
	e := new(struct {
		EncapsulationKey1024
		vg vgEncapsulationKey1024
	})
	ek := &e.EncapsulationKey1024
	ek.vg = &e.vg
	copy(ek.vg.ek[:], b)
	if MLKEM1024CheckEkAuto(&ek.vg.ek) != 1 {
		return nil, errors.New("mlkem: invalid polynomial encoding"), true
	}
	h := sha3.New256()
	h.Write(b)
	h.Sum(ek.h[:0])
	copy(ek.ρ[:], b[EncapsulationKeySize1024-32:])
	return ek, nil, true
}

// vgKemEncaps1024 runs ML-KEM.Encaps_internal with the verified code, if ek is
// in its form, writing the ciphertext to cc.
func vgKemEncaps1024(cc *[CiphertextSize1024]byte, ek *EncapsulationKey1024, m *[messageSize]byte) ([]byte, bool) {
	if ek.vg == nil {
		return nil, false
	}
	K := make([]byte, SharedKeySize)
	scratch := vgScratch1024.Get().(*[vgScratchSize1024]uint64)
	r := MLKEM1024EncapsHAuto(&ek.vg.ek, &ek.h, m, (*[SharedKeySize]byte)(K), cc, scratch)
	vgScratch1024.Put(scratch)
	if r != 1 {
		panic("mlkem: internal error: SampleNTT reached its bound")
	}
	return K, true
}

// vgKemDecaps1024 runs ML-KEM.Decaps_internal with the verified code, if the
// verified code generated dk.
func vgKemDecaps1024(dk *DecapsulationKey1024, c *[CiphertextSize1024]byte) ([]byte, bool) {
	if dk.vg == nil {
		return nil, false
	}
	K := make([]byte, SharedKeySize)
	scratch := vgScratch1024.Get().(*[vgScratchSize1024]uint64)
	r := MLKEM1024DecapsMatrixAuto(&dk.vg.dk, c, (*[SharedKeySize]byte)(K), scratch)
	vgScratch1024.Put(scratch)
	if r != 1 {
		panic("mlkem: internal error: SampleNTT reached its bound")
	}
	return K, true
}
