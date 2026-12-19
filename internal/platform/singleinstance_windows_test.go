//go:build windows

package platform

import (
	"testing"
	"time"
)

func TestAcquireInstanceSingleOwner(t *testing.T) {
	inst, acquired, err := AcquireInstance("TestSingleInstanceOwner", func(string) {})
	if err != nil || !acquired {
		t.Fatalf("first AcquireInstance = (%v, %v), want acquired", acquired, err)
	}
	defer inst.Release()

	// A second attempt while the first owner is alive must not be granted.
	second, acquired2, err2 := AcquireInstance("TestSingleInstanceOwner", nil)
	if err2 != nil {
		t.Fatalf("second AcquireInstance error: %v", err2)
	}
	if acquired2 || second != nil {
		if second != nil {
			second.Release()
		}
		t.Fatal("second AcquireInstance acquired an id that is already owned")
	}

	// Releasing the owner makes the id claimable again.
	inst.Release()
	third, acquired3, err3 := AcquireInstance("TestSingleInstanceOwner", nil)
	if err3 != nil || !acquired3 {
		t.Fatalf("re-acquire after release = (%v, %v), want acquired", acquired3, err3)
	}
	third.Release()
}

func TestInstanceMessageDelivery(t *testing.T) {
	got := make(chan string, 1)
	inst, acquired, err := AcquireInstance("TestSingleInstanceMsg", func(msg string) {
		select {
		case got <- msg:
		default:
		}
	})
	if err != nil || !acquired {
		t.Fatalf("AcquireInstance = (%v, %v), want acquired", acquired, err)
	}
	defer inst.Release()

	if err := SendInstanceMessage("TestSingleInstanceMsg", "settings"); err != nil {
		t.Fatalf("SendInstanceMessage: %v", err)
	}
	select {
	case msg := <-got:
		if msg != "settings" {
			t.Fatalf("received message %q, want %q", msg, "settings")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for the instance message")
	}
}
