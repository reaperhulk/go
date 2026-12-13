// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build !amd64 || purego

package mlkem

type vgDecapsulationKey768 struct{}
type vgEncapsulationKey768 struct{}

func vgKemKeyGen768(*DecapsulationKey768, *[32]byte, *[32]byte) bool    { return false }
func vgExpandedBytes768(*DecapsulationKey768) ([]byte, bool)            { return nil, false }
func vgEncapsulationKeyOf768(*DecapsulationKey768) *EncapsulationKey768 { return nil }
func vgEncapsulationKeyBytes768(_ *EncapsulationKey768, b []byte) ([]byte, bool) {
	return b, false
}
func vgNewEncapsulationKey768([]byte) (*EncapsulationKey768, error, bool) { return nil, nil, false }
func vgKemEncaps768(*[CiphertextSize768]byte, *EncapsulationKey768, *[messageSize]byte) ([]byte, bool) {
	return nil, false
}
func vgKemDecaps768(*DecapsulationKey768, *[CiphertextSize768]byte) ([]byte, bool) {
	return nil, false
}

type vgDecapsulationKey1024 struct{}
type vgEncapsulationKey1024 struct{}

func vgKemKeyGen1024(*DecapsulationKey1024, *[32]byte, *[32]byte) bool     { return false }
func vgExpandedBytes1024(*DecapsulationKey1024) ([]byte, bool)             { return nil, false }
func vgEncapsulationKeyOf1024(*DecapsulationKey1024) *EncapsulationKey1024 { return nil }
func vgEncapsulationKeyBytes1024(_ *EncapsulationKey1024, b []byte) ([]byte, bool) {
	return b, false
}
func vgNewEncapsulationKey1024([]byte) (*EncapsulationKey1024, error, bool) { return nil, nil, false }
func vgKemEncaps1024(*[CiphertextSize1024]byte, *EncapsulationKey1024, *[messageSize]byte) ([]byte, bool) {
	return nil, false
}
func vgKemDecaps1024(*DecapsulationKey1024, *[CiphertextSize1024]byte) ([]byte, bool) {
	return nil, false
}
