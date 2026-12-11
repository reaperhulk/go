// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build (amd64 || arm64) && !purego

package nistec

import (
	"bytes"
	"crypto/internal/impl"
	"crypto/rand"
	"runtime"
	"sync"
	"testing"
)

// The tests in this file check the dispatchers of the verified code
// (vg_amd64.go, vg_arm64.go) under each implementation the CPU can run:
// their results, against the generic code's, and what the Go ABI asks of
// them beyond their results, that the garbage collector and the scheduler
// may run around them and that they run at any depth of the goroutine's
// stack. crypto/ecdh and crypto/ecdsa run their tests, Wycheproof's
// included, under each implementation too.

// vgTestAll runs f under each implementation registered for package nistec
// that the CPU supports, and under the baseline one.
func vgTestAll(t *testing.T, f func(t *testing.T)) {
	t.Cleanup(func() { impl.Reset("nistec") })
	for _, name := range impl.List("nistec") {
		if impl.Select("nistec", name) {
			t.Run(name, f)
		} else {
			t.Run(name, func(t *testing.T) { t.Skip("implementation not supported") })
		}
	}
	impl.Select("nistec", "")
	t.Run("Base", f)
}

// vgCase is one input of the dispatchers and its expected outputs, from the
// generic code (ScalarMult, which has no verified implementation).
type vgCase struct {
	d384, peer384 [48]byte
	pub384        []byte
	peerPt384     [97]byte
	shared384     []byte
	d521, peer521 [66]byte
	pub521        []byte
	peerPt521     [133]byte
	shared521     []byte
}

func newVGCase(t testing.TB) *vgCase {
	c := new(vgCase)
	rand.Read(c.d384[:])
	rand.Read(c.peer384[:])
	c.d384[0] &= 0x7f
	c.peer384[0] &= 0x7f
	g384 := NewP384Point().SetGenerator()
	p, err := NewP384Point().ScalarMult(g384, c.d384[:])
	if err != nil {
		t.Fatal(err)
	}
	c.pub384 = p.Bytes()
	peer, _ := NewP384Point().ScalarMult(g384, c.peer384[:])
	copy(c.peerPt384[:], peer.Bytes())
	sh, _ := NewP384Point().ScalarMult(peer, c.d384[:])
	c.shared384, _ = sh.BytesX()

	rand.Read(c.d521[:])
	rand.Read(c.peer521[:])
	c.d521[0] &= 1
	c.peer521[0] &= 1
	c.d521[1] &= 0x7f // below n
	c.peer521[1] &= 0x7f
	g521 := NewP521Point().SetGenerator()
	p5, err := NewP521Point().ScalarMult(g521, c.d521[:])
	if err != nil {
		t.Fatal(err)
	}
	c.pub521 = p5.Bytes()
	peer5, _ := NewP521Point().ScalarMult(g521, c.peer521[:])
	copy(c.peerPt521[:], peer5.Bytes())
	sh5, _ := NewP521Point().ScalarMult(peer5, c.d521[:])
	c.shared521, _ = sh5.BytesX()
	return c
}

type vgMismatch struct{ name string }

func (e vgMismatch) Error() string { return "nistec: " + e.name + " differs from the generic code" }

// vgFuncs are the dispatchers that take secrets, each run on a vgCase with
// its scratch buffer on the goroutine's stack, as the glue code runs them.
var vgFuncs = []struct {
	name string
	run  func(c *vgCase) error
}{
	{"ECP384PublicKeyAuto", func(c *vgCase) error {
		var out [97]byte
		var scratch [1024]uint64
		if ECP384PublicKeyAuto(&out, &c.d384, &scratch) != 1 || !bytes.Equal(out[:], c.pub384) {
			return vgMismatch{"ECP384PublicKeyAuto"}
		}
		return nil
	}},
	{"ECDHP384Auto", func(c *vgCase) error {
		var out [48]byte
		var scratch [1024]uint64
		if ECDHP384Auto(&out, &c.d384, &c.peerPt384, &scratch) != 1 || !bytes.Equal(out[:], c.shared384) {
			return vgMismatch{"ECDHP384Auto"}
		}
		return nil
	}},
	{"ECP521PublicKeyAuto", func(c *vgCase) error {
		var out [133]byte
		var scratch [1024]uint64
		if ECP521PublicKeyAuto(&out, &c.d521, &scratch) != 1 || !bytes.Equal(out[:], c.pub521) {
			return vgMismatch{"ECP521PublicKeyAuto"}
		}
		return nil
	}},
	{"ECDHP521Auto", func(c *vgCase) error {
		var out [66]byte
		var scratch [2048]uint64
		if ECDHP521Auto(&out, &c.d521, &c.peerPt521, &scratch) != 1 || !bytes.Equal(out[:], c.shared521) {
			return vgMismatch{"ECDHP521Auto"}
		}
		return nil
	}},
}

// TestVGResults checks each dispatcher against the generic code, and that
// ScalarBaseMult, which uses the verified code, agrees with it.
func TestVGResults(t *testing.T) {
	vgTestAll(t, func(t *testing.T) {
		for range 20 {
			c := newVGCase(t)
			for _, f := range vgFuncs {
				if err := f.run(c); err != nil {
					t.Fatal(err)
				}
			}
			p, err := NewP384Point().ScalarBaseMult(c.d384[:])
			if err != nil || !bytes.Equal(p.Bytes(), c.pub384) {
				t.Fatalf("P-384 ScalarBaseMult = %x, %v; want %x", p.Bytes(), err, c.pub384)
			}
			p5, err := NewP521Point().ScalarBaseMult(c.d521[:])
			if err != nil || !bytes.Equal(p5.Bytes(), c.pub521) {
				t.Fatalf("P-521 ScalarBaseMult = %x, %v; want %x", p5.Bytes(), err, c.pub521)
			}
		}
	})
}

// TestVGRejects checks that the dispatchers reject scalars out of range and
// invalid peer keys, writing zeros, and that ScalarBaseMult then gives what
// the generic code gives.
func TestVGRejects(t *testing.T) {
	vgTestAll(t, func(t *testing.T) {
		c := newVGCase(t)
		var scratch [2048]uint64
		var zero384 [48]byte
		out := [97]byte{1}
		if r := ECP384PublicKeyAuto(&out, &zero384, (*[1024]uint64)(scratch[:1024])); r != 0 || out != [97]byte{} {
			t.Errorf("P-384 public key of 0: %d, %x", r, out)
		}
		if p, err := NewP384Point().ScalarBaseMult(zero384[:]); err != nil || !bytes.Equal(p.Bytes(), []byte{0}) {
			t.Errorf("P-384 ScalarBaseMult(0) = %x, %v", p.Bytes(), err)
		}
		var big521 [66]byte
		big521[0] = 1
		for i := 1; i < len(big521); i++ {
			big521[i] = 0xff
		}
		out5 := [133]byte{1}
		if r := ECP521PublicKeyAuto(&out5, &big521, (*[1024]uint64)(scratch[:1024])); r != 0 || out5 != [133]byte{} {
			t.Errorf("P-521 public key of 2^521-1: %d, %x", r, out5)
		}
		g := NewP521Point().SetGenerator()
		want, _ := NewP521Point().ScalarMult(g, big521[:])
		if p, err := NewP521Point().ScalarBaseMult(big521[:]); err != nil || !bytes.Equal(p.Bytes(), want.Bytes()) {
			t.Errorf("P-521 ScalarBaseMult(2^521-1) = %x, %v; want %x", p.Bytes(), err, want.Bytes())
		}

		bad := c.peerPt384
		bad[len(bad)-1] ^= 1 // off the curve
		sh := [48]byte{1}
		if r := ECDHP384Auto(&sh, &c.d384, &bad, (*[1024]uint64)(scratch[:1024])); r != 0 || sh != [48]byte{} {
			t.Errorf("P-384 ECDH with a point off the curve: %d, %x", r, sh)
		}
		bad5 := c.peerPt521
		bad5[len(bad5)-1] ^= 1
		sh5 := [66]byte{1}
		if r := ECDHP521Auto(&sh5, &c.d521, &bad5, &scratch); r != 0 || sh5 != [66]byte{} {
			t.Errorf("P-521 ECDH with a point off the curve: %d, %x", r, sh5)
		}
	})
}

// TestVGConcurrentGC runs every dispatcher on many goroutines while others
// collect garbage, preempt and grow stacks, and checks each result.
func TestVGConcurrentGC(t *testing.T) {
	n := 100
	if testing.Short() {
		n = 10
	}
	vgTestAll(t, func(t *testing.T) {
		c := newVGCase(t)
		stop := make(chan struct{})
		var bg sync.WaitGroup
		bg.Go(func() {
			for {
				select {
				case <-stop:
					return
				default:
					runtime.GC()
				}
			}
		})
		bg.Go(func() {
			var sink [][]byte
			for {
				select {
				case <-stop:
					return
				default:
					sink = append(sink, make([]byte, 1<<10))
					if len(sink) > 1<<10 {
						sink = nil
					}
					runtime.Gosched()
				}
			}
		})
		var wg sync.WaitGroup
		errs := make(chan error, len(vgFuncs)*4)
		for _, f := range vgFuncs {
			for range 4 {
				wg.Go(func() {
					for range n {
						if err := f.run(c); err != nil {
							errs <- err
							return
						}
					}
				})
			}
		}
		wg.Wait()
		close(stop)
		bg.Wait()
		close(errs)
		for err := range errs {
			t.Error(err)
		}
	})
}

// vgAtDepth runs f depth calls deep, each frame holding pad bytes, so that
// it starts at every offset from the end of the goroutine's stack and the
// stack grows (and moves) between calls.
//
//go:noinline
func vgAtDepth(c *vgCase, f func(*vgCase) error, depth int, pad byte) error {
	var frame [64]byte
	frame[pad%64] = pad
	if depth > 0 {
		if err := vgAtDepth(c, f, depth-1, pad+1); err != nil {
			return err
		}
	} else if err := f(c); err != nil {
		return err
	}
	if frame[pad%64] != pad {
		return vgMismatch{"stack frame"}
	}
	return nil
}

// TestVGStackDepth runs every dispatcher at many depths of a new goroutine's
// stack, each on its own goroutine so that its stack starts small.
func TestVGStackDepth(t *testing.T) {
	maxDepth := 300
	if testing.Short() {
		maxDepth = 40
	}
	vgTestAll(t, func(t *testing.T) {
		c := newVGCase(t)
		for _, f := range vgFuncs {
			for depth := 0; depth <= maxDepth; depth += 1 + depth/16 {
				done := make(chan error)
				go func() { done <- vgAtDepth(c, f.run, depth, byte(depth)) }()
				if err := <-done; err != nil {
					t.Fatalf("%s at depth %d: %v", f.name, depth, err)
				}
			}
		}
	})
}
