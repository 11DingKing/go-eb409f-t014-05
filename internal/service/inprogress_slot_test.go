package service

import (
	"testing"

	"energyops/internal/domain"
)

// TestDispatch_InProgressOrderStillHoldsCabinSlot checks the single-occupancy
// rule while a crew is on site: once work is in progress on a cabin window, a
// second order of equal severity must queue instead of taking the same slot.
func TestDispatch_InProgressOrderStillHoldsCabinSlot(t *testing.T) {
	// Only hours 1-2 are low-valley, so both orders target the same window.
	d, st, _, _ := newTestService(t, forecastLowHours(1, 2))
	saveCabin(t, st, "cabin-x", "zone-a")

	first, err := d.ReportAlarm("cabin-x", 55, false, "d1")
	if err != nil {
		t.Fatal(err)
	}
	if err := toRepair(d, first.ID, "d1", domain.FaultLevelMajor); err != nil {
		t.Fatal(err)
	}
	if _, err := d.LockWindow(first.ID, "leader-1"); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Start(first.ID, "leader-1"); err != nil {
		t.Fatal(err)
	}
	if got, _ := st.GetOrder(first.ID); got.Status != domain.StatusInProgress {
		t.Fatalf("first order status = %s, want in_progress", got.Status)
	}

	second, err := d.ReportAlarm("cabin-x", 55, false, "d1")
	if err != nil {
		t.Fatal(err)
	}
	if err := toRepair(d, second.ID, "d1", domain.FaultLevelMajor); err != nil {
		t.Fatal(err)
	}
	if _, err := d.LockWindow(second.ID, "leader-1"); err != nil {
		t.Fatal(err)
	}

	gotSecond, _ := st.GetOrder(second.ID)
	if gotSecond.Status != domain.StatusQueued {
		t.Errorf("second order must queue while the crew is on site, got %s", gotSecond.Status)
	}
	gotFirst, _ := st.GetOrder(first.ID)
	if gotFirst.Status != domain.StatusInProgress {
		t.Errorf("the in-progress order must keep its window, got %s", gotFirst.Status)
	}

	holding := 0
	for _, o := range st.ListOrders() {
		if o.CabinID != "cabin-x" {
			continue
		}
		switch o.Status {
		case domain.StatusWindowLocked, domain.StatusSigned, domain.StatusInProgress:
			holding++
		}
	}
	if holding != 1 {
		t.Errorf("orders holding the cabin slot = %d, want exactly 1", holding)
	}
}
