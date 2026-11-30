package license

import (
	"errors"
	"strings"
	"testing"
	"time"
)

const (
	testMonitoringAccount = "742884460764"
	testSourceA           = "322077175254"
	testSourceB           = "102147727378"
	testSourceC           = "545734669840"
	testSourceD           = "999988887777"
)

func proAccountsToken(t *testing.T, now time.Time, processorAccounts []string) string {
	t.Helper()
	scope := &Scope{Accounts: []string{testSourceA, testSourceB, testSourceC}}
	if processorAccounts != nil {
		scope.Custom = map[string][]string{ScopeProcessorAccounts: processorAccounts}
	}
	return signTestToken(&Claims{
		ID:        "lic_pro_accounts",
		Customer:  Customer{Name: "Accounts Corp"},
		Product:   "otel-aws-log-processor",
		Plan:      TierPro,
		Scope:     scope,
		Limits:    &Limits{MaxAccounts: 3},
		IssuedAt:  now,
		ExpiresAt: now.AddDate(1, 0, 0),
	}, testPrivKey)
}

func TestProcessorAccount_AllowedWithoutUsingASourceSlot(t *testing.T) {
	now := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	token := proAccountsToken(t, now, []string{testMonitoringAccount})

	status, err := Enforce(EnforcementOptions{
		Environment:      "production",
		EnforcementMode:  "strict",
		LicenseKey:       token,
		CallerAccountID:  testMonitoringAccount,
		SourceAccountIDs: []string{testSourceA, testSourceB, testSourceC, testMonitoringAccount},
		AccountTracker:   NewResourceTracker(),
		PublicKey:        testPubKey,
		EvaluationTime:   now,
	})
	if err != nil {
		t.Fatalf("monitoring account plus 3 source accounts should be allowed on Pro, got %v", err)
	}
	if !status.Valid {
		t.Errorf("expected valid status, got %+v", status)
	}
}

func TestProcessorAccount_CallerNotListed(t *testing.T) {
	now := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	token := proAccountsToken(t, now, nil)

	status, err := Enforce(EnforcementOptions{
		Environment:     "production",
		EnforcementMode: "strict",
		LicenseKey:      token,
		CallerAccountID: testMonitoringAccount,
		PublicKey:       testPubKey,
		EvaluationTime:  now,
	})
	if err == nil {
		t.Fatal("expected account mismatch when the processor account is not on the license")
	}
	if status.StatusReason != "account_mismatch" || !strings.Contains(status.Message, "add '"+testMonitoringAccount+"' to the license's processor accounts") {
		t.Errorf("expected an actionable account_mismatch message, got %+v", status)
	}
}

func TestProcessorAccount_ListRestrictsWhereProcessorRuns(t *testing.T) {
	now := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	token := proAccountsToken(t, now, []string{testMonitoringAccount})

	// A source account is not a processor account once processor accounts are listed.
	_, err := Enforce(EnforcementOptions{
		Environment:     "production",
		EnforcementMode: "strict",
		LicenseKey:      token,
		CallerAccountID: testSourceA,
		PublicKey:       testPubKey,
		EvaluationTime:  now,
	})
	if err == nil {
		t.Fatal("expected the processor to be limited to its listed accounts")
	}
}

func TestSourceAccount_NotListed(t *testing.T) {
	now := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	token := proAccountsToken(t, now, []string{testMonitoringAccount})

	status, err := Enforce(EnforcementOptions{
		Environment:      "production",
		EnforcementMode:  "strict",
		LicenseKey:       token,
		CallerAccountID:  testMonitoringAccount,
		SourceAccountIDs: []string{testSourceD},
		PublicKey:        testPubKey,
		EvaluationTime:   now,
	})
	if err == nil || status.StatusReason != "source_account_mismatch" {
		t.Fatalf("expected source_account_mismatch for an unlisted source, got %+v err=%v", status, err)
	}
}

func TestMaxAccounts_EnforcedWhenAccountsNotListed(t *testing.T) {
	now := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	token := signTestToken(&Claims{
		ID:        "lic_ent_max_accounts",
		Customer:  Customer{Name: "Max Corp"},
		Product:   "otel-aws-log-processor",
		Plan:      TierEnterprise,
		Limits:    &Limits{MaxAccounts: 2},
		Scope:     &Scope{Custom: map[string][]string{ScopeProcessorAccounts: {testMonitoringAccount}}},
		IssuedAt:  now,
		ExpiresAt: now.AddDate(1, 0, 0),
	}, testPrivKey)
	tracker := NewResourceTracker()
	opts := EnforcementOptions{
		Environment:     "production",
		EnforcementMode: "strict",
		LicenseKey:      token,
		CallerAccountID: testMonitoringAccount,
		AccountTracker:  tracker,
		PublicKey:       testPubKey,
		EvaluationTime:  now,
	}

	opts.SourceAccountIDs = []string{testSourceA, testMonitoringAccount}
	if _, err := Enforce(opts); err != nil {
		t.Fatalf("first source account should be allowed, got %v", err)
	}
	opts.SourceAccountIDs = []string{testSourceB}
	if _, err := Enforce(opts); err != nil {
		t.Fatalf("second source account should be allowed, got %v", err)
	}
	opts.SourceAccountIDs = []string{testSourceC}
	status, err := Enforce(opts)
	if !errors.Is(err, ErrResourceQuotaExceeded) || status.StatusReason != "account_quota_exceeded" {
		t.Fatalf("third distinct source account should exceed max_accounts=2, got %+v err=%v", status, err)
	}
}
