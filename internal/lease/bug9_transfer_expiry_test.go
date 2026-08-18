package lease

import "testing"

func TestTransferPreservesOriginalExpiry(t *testing.T) {
	m, clk := newManager(t)
	acquired, err := m.Acquire("transfer-expiry", "holder-a", 100)
	if err != nil {
		t.Fatal(err)
	}
	clk.Advance(40)
	transferred, err := m.Transfer(acquired.LeaseID, acquired.FencingToken, "holder-b")
	if err != nil {
		t.Fatal(err)
	}
	if transferred.ExpiresAt != acquired.ExpiresAt {
		t.Fatalf("transfer expiry = %d, want original %d", transferred.ExpiresAt, acquired.ExpiresAt)
	}
}
