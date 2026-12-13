// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build !amd64 || purego

package mldsa

type vgPrivateKey struct{}

func vgNewPrivateKey(*PrivateKey, *[32]byte) bool             { return false }
func vgSign(*PrivateKey, *[64]byte, *[32]byte) ([]byte, bool) { return nil, false }
func vgVerify(*PublicKey, *[64]byte, []byte) (error, bool)    { return nil, false }
func vgSemiExpandedBytes(*PrivateKey) ([]byte, bool)          { return nil, false }
