package inventory

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync/atomic"
	"testing"
	"time"

	"netconfig/internal/domain"
	"netconfig/internal/secret"
	"netconfig/internal/store"
)

type fakeReader struct {
	records []domain.SourceRecord
	err     error
}

func (f fakeReader) Read(context.Context, SourceConfig, string) ([]domain.SourceRecord, error) {
	return f.records, f.err
}

type fakeRuntime struct {
	applied []domain.DeviceConfig
}

func (f *fakeRuntime) ApplyDevices(_ context.Context, devices []domain.DeviceConfig) error {
	f.applied = append(f.applied, devices...)
	return nil
}

func newSyncFixture(t *testing.T, records []domain.SourceRecord, readErr error) (*Synchronizer, *store.DeviceRepository, *fakeRuntime) {
	t.Helper()
	dsn := fmt.Sprintf("file:sync_%d?mode=memory&cache=shared", time.Now().UnixNano())
	db, err := store.Open(context.Background(), dsn)
	if err != nil {
		t.Fatal(err)
	}
	cipher, _ := secret.NewCipher(make([]byte, 32))
	sources := store.NewInventorySourceRepository(db, cipher)
	devices := store.NewDeviceRepository(db, cipher)
	_, err = sources.SaveSource(context.Background(), domain.SourceConfig{ID: "csv", Name: "CSV", Type: "csv", Active: true, MissingPolicy: "disable", EnableNew: true, EnableReturning: true}, nil)
	if err != nil {
		t.Fatal(err)
	}
	runtime := &fakeRuntime{}
	synchronizer := NewSynchronizer(db, sources, devices, map[string]Reader{"csv": fakeReader{records: records, err: readErr}}, runtime)
	return synchronizer, devices, runtime
}

func TestSyncAddsDeviceWithAssignment(t *testing.T) {
	synchronizer, devices, runtime := newSyncFixture(t, []domain.SourceRecord{{ExternalID: "1", Hostname: "sw1", Address: "192.0.2.1", Vendor: "Cisco", Model: "C9300"}}, nil)
	if err := synchronizer.DB.Create(&store.AssignmentRuleModel{ID: "cisco", SourceID: "csv", Priority: 1, Vendor: "Cisco", ModelsJSON: "[]", ProfileName: "cisco", Transport: "ssh", Port: 22, HostKeyPolicy: "insecure"}).Error; err != nil {
		t.Fatal(err)
	}
	summary, err := synchronizer.Sync(context.Background(), "csv", "admin")
	if err != nil || summary.Added != 1 {
		t.Fatalf("unexpected sync: %+v %v", summary, err)
	}
	items, _ := devices.ListDevices(context.Background(), false)
	if len(items) != 1 || items[0].ProfileName != "cisco" || !items[0].Active || items[0].Origin != "source" {
		t.Fatalf("unexpected device: %+v", items)
	}
	if len(runtime.applied) != 1 {
		t.Fatal("runtime was not updated")
	}
}

func TestSyncAssignsExistingUnassignedDevice(t *testing.T) {
	synchronizer, devices, runtime := newSyncFixture(t, []domain.SourceRecord{{ExternalID: "1", Hostname: "sw1", Address: "192.0.2.1", Vendor: "Cisco", Model: "C9300"}}, nil)
	_, err := devices.SaveDevice(context.Background(), domain.DeviceConfig{
		Device: domain.Device{ID: "old", Hostname: "sw1", Address: "192.0.2.1", Vendor: "Cisco", Model: "C9300"},
		Origin: "source", SourceID: "csv", ExternalID: "1", Active: false, DisabledReason: "no_assignment",
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err = synchronizer.DB.Create(&store.AssignmentRuleModel{ID: "cisco", SourceID: "csv", Priority: 1, Vendor: "Cisco", ModelsJSON: "[]", ProfileName: "cisco", Transport: "ssh", Port: 22, HostKeyPolicy: "insecure"}).Error; err != nil {
		t.Fatal(err)
	}
	summary, err := synchronizer.Sync(context.Background(), "csv", "admin")
	if err != nil || summary.Updated != 1 {
		t.Fatalf("unexpected sync: %+v %v", summary, err)
	}
	items, _ := devices.ListDevices(context.Background(), false)
	if len(items) != 1 || items[0].ProfileName != "cisco" || !items[0].Active || items[0].DisabledReason != "" {
		t.Fatalf("existing device was not assigned: %+v", items)
	}
	if len(runtime.applied) != 1 || !runtime.applied[0].Active {
		t.Fatalf("assigned device was not published: %+v", runtime.applied)
	}
}

func TestSyncRefreshesAssignmentMethodsOnExistingDevice(t *testing.T) {
	synchronizer, devices, runtime := newSyncFixture(t, []domain.SourceRecord{{ExternalID: "1", Hostname: "sw1", Address: "192.0.2.1", Vendor: "Cisco", Model: "C9300"}}, nil)
	_, err := devices.SaveDevice(context.Background(), domain.DeviceConfig{
		Device: domain.Device{ID: "old", Hostname: "sw1", Address: "192.0.2.1", Vendor: "Cisco", Model: "C9300", ProfileName: "cisco"},
		Origin: "source", SourceID: "csv", ExternalID: "1", Active: true, Transport: "ssh", Port: 22,
		Methods: []domain.ConnectionMethod{{Transport: "ssh", Port: 22}},
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err = synchronizer.DB.Create(&store.AssignmentRuleModel{ID: "cisco", SourceID: "csv", Priority: 1, Vendor: "Cisco", ModelsJSON: "[]", ProfileName: "cisco", Transport: "telnet", Port: 23, MethodsJSON: `[{"transport":"telnet","port":23},{"transport":"ssh","port":6522}]`, HostKeyPolicy: "insecure"}).Error; err != nil {
		t.Fatal(err)
	}
	summary, err := synchronizer.Sync(context.Background(), "csv", "admin")
	if err != nil || summary.Updated != 1 {
		t.Fatalf("unexpected sync: %+v %v", summary, err)
	}
	items, _ := devices.ListDevices(context.Background(), false)
	if len(items) != 1 || len(items[0].Methods) != 2 || items[0].Methods[0].Transport != "telnet" || items[0].Methods[1].Port != 6522 {
		t.Fatalf("assignment methods were not refreshed: %+v", items)
	}
	if len(runtime.applied) != 1 || len(runtime.applied[0].Methods) != 2 {
		t.Fatalf("runtime methods were not refreshed: %+v", runtime.applied)
	}
}

func TestSyncSourceFailureDoesNotDisableInventory(t *testing.T) {
	synchronizer, devices, runtime := newSyncFixture(t, nil, errors.New("source unavailable"))
	password := "secret"
	_, err := devices.SaveDevice(context.Background(), domain.DeviceConfig{Device: domain.Device{ID: "old", Hostname: "sw1", Address: "192.0.2.1", Vendor: "Cisco", Model: "C9300", ProfileName: "cisco"}, Origin: "source", SourceID: "csv", ExternalID: "1", Active: true}, &password)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = synchronizer.Sync(context.Background(), "csv", "admin"); err == nil {
		t.Fatal("source error was ignored")
	}
	items, _ := devices.ListDevices(context.Background(), false)
	if !items[0].Active || items[0].Missing || len(runtime.applied) != 0 {
		t.Fatal("failed source changed inventory")
	}
}

func TestSyncDisableAndReturn(t *testing.T) {
	reader := &mutableReader{}
	synchronizer, devices, _ := newSyncFixture(t, nil, nil)
	synchronizer.Readers["csv"] = reader
	password := "secret"
	_, err := devices.SaveDevice(context.Background(), domain.DeviceConfig{Device: domain.Device{ID: "old", Hostname: "sw1", Address: "192.0.2.1", Vendor: "Cisco", Model: "C9300", ProfileName: "cisco"}, Origin: "source", SourceID: "csv", ExternalID: "1", Active: true, DisabledReason: "missing_from_source"}, &password)
	if err != nil {
		t.Fatal(err)
	}
	summary, err := synchronizer.Sync(context.Background(), "csv", "admin")
	if err != nil || summary.Disabled != 1 {
		t.Fatalf("unexpected disable: %+v %v", summary, err)
	}
	items, _ := devices.ListDevices(context.Background(), false)
	if items[0].Active {
		t.Fatal("missing device stayed active")
	}
	reader.records = []domain.SourceRecord{{ExternalID: "1", Hostname: "sw1", Address: "192.0.2.1", Vendor: "Cisco", Model: "C9300"}}
	if _, err = synchronizer.Sync(context.Background(), "csv", "admin"); err != nil {
		t.Fatal(err)
	}
	items, _ = devices.ListDevices(context.Background(), false)
	if !items[0].Active || items[0].Missing {
		t.Fatal("returned device was not restored")
	}
}

func TestSyncPreservesDevicePassword(t *testing.T) {
	synchronizer, devices, _ := newSyncFixture(t, []domain.SourceRecord{{ExternalID: "1", Hostname: "renamed", Address: "192.0.2.1", Vendor: "Cisco", Model: "C9300"}}, nil)
	password := "secret"
	_, err := devices.SaveDevice(context.Background(), domain.DeviceConfig{Device: domain.Device{ID: "old", Hostname: "sw1", Address: "192.0.2.1", Vendor: "Cisco", Model: "C9300", ProfileName: "cisco"}, Origin: "source", SourceID: "csv", ExternalID: "1", Active: true}, &password)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = synchronizer.Sync(context.Background(), "csv", "admin"); err != nil {
		t.Fatal(err)
	}
	target, err := devices.Target(context.Background(), "old")
	if err != nil || target.Password != password {
		t.Fatalf("password was lost: %v", err)
	}
}

type mutableReader struct{ records []domain.SourceRecord }

func (m *mutableReader) Read(context.Context, SourceConfig, string) ([]domain.SourceRecord, error) {
	return m.records, nil
}

func TestSyncPreservesManualOverrides(t *testing.T) {
	synchronizer, devices, _ := newSyncFixture(t, []domain.SourceRecord{{ExternalID: "1", Hostname: "new-name", Address: "192.0.2.2", Vendor: "Cisco", Model: "C9300"}}, nil)
	password := "secret"
	_, err := devices.SaveDevice(context.Background(), domain.DeviceConfig{Device: domain.Device{ID: "old", Hostname: "manual-name", Address: "192.0.2.1", Vendor: "Cisco", Model: "C9300", ProfileName: "custom"}, Origin: "source", SourceID: "csv", ExternalID: "1", Overrides: []string{"hostname", "profile_name"}, Active: true}, &password)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = synchronizer.Sync(context.Background(), "csv", "admin"); err != nil {
		t.Fatal(err)
	}
	items, _ := devices.ListDevices(context.Background(), false)
	if items[0].Hostname != "manual-name" || items[0].Address != "192.0.2.2" || items[0].ProfileName != "custom" {
		t.Fatalf("override was overwritten: %+v", items[0])
	}
}

func TestSyncSerializesSameSource(t *testing.T) {
	reader := &blockingReader{started: make(chan struct{}), release: make(chan struct{})}
	synchronizer, _, _ := newSyncFixture(t, nil, nil)
	synchronizer.Readers["csv"] = reader
	var calls atomic.Int32
	go func() { _, _ = synchronizer.Sync(context.Background(), "csv", "admin"); calls.Add(1) }()
	<-reader.started
	if _, err := synchronizer.Sync(context.Background(), "csv", "admin"); err == nil {
		t.Fatal("parallel sync was accepted")
	}
	close(reader.release)
	deadline := time.After(time.Second)
	for calls.Load() == 0 {
		select {
		case <-deadline:
			t.Fatal("first sync did not finish")
		default:
			time.Sleep(time.Millisecond)
		}
	}
}

type blockingReader struct{ started, release chan struct{} }

func (b *blockingReader) Read(context.Context, SourceConfig, string) ([]domain.SourceRecord, error) {
	close(b.started)
	<-b.release
	return nil, nil
}

func TestSyncRecordsActor(t *testing.T) {
	synchronizer, devices, _ := newSyncFixture(t, []domain.SourceRecord{{ExternalID: "1", Hostname: "sw1", Address: "192.0.2.1", Vendor: "Cisco", Model: "C9300"}}, nil)
	if _, err := synchronizer.Sync(context.Background(), "csv", "admin"); err != nil {
		t.Fatal(err)
	}
	items, err := devices.ListDevices(context.Background(), false)
	if err != nil || len(items) != 1 {
		t.Fatalf("unexpected inventory: %v %#v", err, items)
	}
	if items[0].UpdatedBy != "admin" {
		t.Fatalf("updated_by = %q, want admin", items[0].UpdatedBy)
	}
}

func TestApplySourceStateUpdatesRuntimeWithoutChangingDeviceState(t *testing.T) {
	synchronizer, devices, runtime := newSyncFixture(t, nil, nil)
	password := "secret"
	_, err := devices.SaveDevice(context.Background(), domain.DeviceConfig{
		Device: domain.Device{ID: "source-device", Hostname: "sw1", ProfileName: "cisco"},
		Origin: "source", SourceID: "csv", ExternalID: "1", Active: true,
	}, &password)
	if err != nil {
		t.Fatal(err)
	}
	if err = synchronizer.ApplySourceState(context.Background(), "csv", false); err != nil {
		t.Fatal(err)
	}
	if len(runtime.applied) != 1 || runtime.applied[0].Active {
		t.Fatalf("disabled source stayed in runtime: %+v", runtime.applied)
	}
	stored, err := devices.ListDevices(context.Background(), false)
	if err != nil || len(stored) != 1 || !stored[0].Active {
		t.Fatalf("device state was changed in ORM: %+v %v", stored, err)
	}
	runtime.applied = nil
	if err = synchronizer.ApplySourceState(context.Background(), "csv", true); err != nil {
		t.Fatal(err)
	}
	if len(runtime.applied) != 1 || !runtime.applied[0].Active {
		t.Fatalf("enabled source was not restored in runtime: %+v", runtime.applied)
	}
}

func TestSyncRejectsDisabledSource(t *testing.T) {
	synchronizer, _, runtime := newSyncFixture(t, nil, nil)
	sources := store.NewInventorySourceRepository(synchronizer.DB, nil)
	source, err := sources.GetSource(context.Background(), "csv")
	if err != nil {
		t.Fatal(err)
	}
	source.Active = false
	if _, err = sources.SaveSource(context.Background(), source, nil); err != nil {
		t.Fatal(err)
	}
	if _, err = synchronizer.Sync(context.Background(), "csv", "admin"); err == nil {
		t.Fatal("disabled source was synchronized")
	}
	if len(runtime.applied) != 0 {
		t.Fatalf("disabled source changed runtime: %+v", runtime.applied)
	}
}

func TestSyncWritesGeneralJournalForManualAndScheduledRuns(t *testing.T) {
	for _, test := range []struct {
		name    string
		actor   string
		readErr error
		result  string
	}{
		{name: "success", actor: "inventory-scheduler", result: "success"},
		{name: "failure", actor: "admin", readErr: errors.New("source unavailable"), result: "failed"},
	} {
		t.Run(test.name, func(t *testing.T) {
			synchronizer, _, _ := newSyncFixture(t, nil, test.readErr)
			_, _ = synchronizer.Sync(context.Background(), "csv", test.actor)
			var event store.LogEventModel
			if err := synchronizer.DB.Where("action = ? AND username = ?", "inventory-source.sync", test.actor).First(&event).Error; err != nil {
				t.Fatalf("synchronization was not written to general journal: %v", err)
			}
			if event.Result != test.result || event.Subject != "csv" {
				t.Fatalf("unexpected journal event: %+v", event)
			}
		})
	}
}

func TestSyncReportsDuplicateHostnameAndAddressWithoutRejectingDevices(t *testing.T) {
	synchronizer, devices, _ := newSyncFixture(t, []domain.SourceRecord{{ExternalID: "new", Hostname: "CORE-SW", Address: "192.0.2.20", Vendor: "Cisco", Model: "C9300"}}, nil)
	_, err := devices.SaveDevice(context.Background(), domain.DeviceConfig{Device: domain.Device{ID: "existing", Hostname: "core-sw", Address: "192.0.2.20", ProfileName: "cisco"}, Origin: "source", SourceID: "other", Active: true}, nil)
	if err != nil {
		t.Fatal(err)
	}
	summary, err := synchronizer.Sync(context.Background(), "csv", "admin")
	if err != nil || summary.Added != 1 {
		t.Fatalf("unexpected sync: %+v %v", summary, err)
	}
	if len(summary.Duplicates) != 1 {
		t.Fatalf("duplicates were not reported: %#v", summary.Duplicates)
	}
	duplicate := summary.Duplicates[0]
	ids := []string{duplicate.DeviceID, duplicate.OtherDeviceID}
	if !slices.Contains(ids, StableDeviceID("csv", "new")) || !slices.Contains(ids, "existing") || !duplicate.Hostname || !duplicate.Address {
		t.Fatalf("unexpected duplicate: %#v", duplicate)
	}
}

func TestSyncRecordsConflictError(t *testing.T) {
	synchronizer, devices, _ := newSyncFixture(t, []domain.SourceRecord{{ExternalID: "external", Hostname: "sw1", Address: "192.0.2.1", Vendor: "Cisco", Model: "C9300"}}, nil)
	password := "secret"
	_, err := devices.SaveDevice(context.Background(), domain.DeviceConfig{Device: domain.Device{ID: StableDeviceID("csv", "external"), Hostname: "manual", Address: "192.0.2.2", Vendor: "Cisco", Model: "C9300", ProfileName: "cisco"}, Origin: "manual", Active: true}, &password)
	if err != nil {
		t.Fatal(err)
	}
	summary, err := synchronizer.Sync(context.Background(), "csv", "admin")
	if err != nil || summary.Errors != 1 || summary.Skipped != 1 {
		t.Fatalf("unexpected summary: %+v %v", summary, err)
	}
	var run store.InventorySyncRunModel
	if err = synchronizer.DB.First(&run).Error; err != nil {
		t.Fatal(err)
	}
	sources := store.NewInventorySourceRepository(synchronizer.DB, nil)
	errors, err := sources.ListSyncErrors(context.Background(), run.ID)
	if err != nil || len(errors) != 1 || errors[0].ExternalID != "external" || errors[0].Code != "device_id_conflict" {
		t.Fatalf("conflict was not recorded: %#v %v", errors, err)
	}
}
