package config

import "testing"

func TestOfflineRetentionDaysValidationAndPatch(t *testing.T) {
	validValues := []int{0, 30, 90, 180, 365}
	for _, v := range validValues {
		if !IsValidOfflineRetentionDays(v) {
			t.Fatalf("expected %d to be valid offline retention days", v)
		}
	}
	for _, bad := range []int{-1, 1, 7, 60, 120, 730} {
		if IsValidOfflineRetentionDays(bad) {
			t.Fatalf("expected %d to be invalid offline retention days", bad)
		}
	}

	cur := DefaultAppSettings()
	zero := 0
	cur = ApplySettingsPatch(cur, AppSettingsPatch{OfflineRetentionDays: &zero})
	if cur.OfflineRetentionDays != 0 {
		t.Fatalf("expected OfflineRetentionDays=0, got %d", cur.OfflineRetentionDays)
	}

	year := 365
	cur = ApplySettingsPatch(cur, AppSettingsPatch{OfflineRetentionDays: &year})
	if cur.OfflineRetentionDays != 365 {
		t.Fatalf("expected OfflineRetentionDays=365, got %d", cur.OfflineRetentionDays)
	}

	invalid := 45
	cur = ApplySettingsPatch(cur, AppSettingsPatch{OfflineRetentionDays: &invalid})
	if cur.OfflineRetentionDays != 365 {
		t.Fatalf("invalid patch should be ignored, got %d", cur.OfflineRetentionDays)
	}
}
