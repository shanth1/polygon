package tap

import "testing"

func TestNewAdapterRequiresIPv4Subnet(t *testing.T) {
	if _, err := NewAdapter(nil, "fd00::/64"); err == nil {
		t.Fatal("expected IPv6 subnet rejection")
	}
	adapter, err := NewAdapter(nil, "10.10.0.0/24")
	if err != nil {
		t.Fatal(err)
	}
	if adapter.prefix.Bits() != 24 {
		t.Fatalf("unexpected prefix: %s", adapter.prefix)
	}
}
