// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build !(amd64 || arm64) || purego

package nistec

import "errors"

func p224ScalarBaseMultAsm(p *P224Point, scalar []byte) bool { return false }
func p384ScalarBaseMultAsm(p *P384Point, scalar []byte) bool { return false }
func p521ScalarBaseMultAsm(p *P521Point, scalar []byte) bool { return false }

var errNoAsm = errors.New("nistec: no assembly implementation")

// P384PublicKeyAsm has no implementation here: see vg_glue.go.
func P384PublicKeyAsm(d []byte) ([]byte, bool) { return nil, false }

// P521PublicKeyAsm has no implementation here: see vg_glue.go.
func P521PublicKeyAsm(d []byte) ([]byte, bool) { return nil, false }

// P384ECDHAsm has no implementation here: see vg_glue.go.
func P384ECDHAsm(d, peer []byte) ([]byte, error) { return nil, errNoAsm }

// P521ECDHAsm has no implementation here: see vg_glue.go.
func P521ECDHAsm(d, peer []byte) ([]byte, error) { return nil, errNoAsm }

// P384VerifyAsm has no implementation here: see vg_glue.go.
func P384VerifyAsm(pub, hash, r, s []byte) (valid, ok bool) { return false, false }

// P521VerifyAsm has no implementation here: see vg_glue.go.
func P521VerifyAsm(pub, hash, r, s []byte) (valid, ok bool) { return false, false }
