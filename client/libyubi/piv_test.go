package libyubi

import (
	"bytes"
	"context"
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"errors"
	"fmt"
	"io"
	"testing"
	"testing/synctest"

	"github.com/foks-proj/go-foks/lib/core"
	proto "github.com/foks-proj/go-foks/proto/lib"
	"github.com/go-piv/piv-go/v2/piv"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Simulate the PIV device below RealCard. Neither discovery nor a rejected
// request may issue a write, even if the device would accept it.
type recordedPIV struct {
	pivDevice
	version          piv.Version
	key              *ecdsa.PublicKey
	keys             map[uint32]piv.Origin
	certs            map[uint32]bool
	infoErr, certErr error
	writes           []uint32
	metadataWrites   int
	metadata         *piv.Metadata
	serial           uint32
	duringSerial     func()
	privateCalls     int
	privateKey       func(piv.KeyAuth) (crypto.PrivateKey, error)
	management       []byte
	verifyErr        error
	duringVerify     func()
}

type cardStatus uint16

func (s cardStatus) Status() uint16 { return uint16(s) }
func (s cardStatus) Error() string  { return "card status" }

func (p *recordedPIV) Version() piv.Version { return p.version }
func (p *recordedPIV) Serial() (uint32, error) {
	if p.duringSerial != nil {
		p.duringSerial()
	}
	return p.serial, nil
}
func (p *recordedPIV) Close() error { return nil }
func (p *recordedPIV) KeyInfo(s piv.Slot) (piv.KeyInfo, error) {
	if p.infoErr != nil {
		return piv.KeyInfo{}, p.infoErr
	}
	if origin, ok := p.keys[s.Key]; ok {
		return piv.KeyInfo{Origin: origin, Algorithm: piv.AlgorithmEC256, PublicKey: p.key}, nil
	}
	return piv.KeyInfo{}, fmt.Errorf("key: %w", cardStatus(0x6a88))
}
func (p *recordedPIV) Certificate(s piv.Slot) (*x509.Certificate, error) {
	if p.certErr != nil {
		return nil, p.certErr
	}
	if p.certs[s.Key] {
		return &x509.Certificate{PublicKey: p.key}, nil
	}
	return nil, fmt.Errorf("object: %w", piv.ErrNotFound)
}
func (p *recordedPIV) Attest(s piv.Slot) (*x509.Certificate, error) {
	if p.keys[s.Key] == piv.OriginGenerated {
		return &x509.Certificate{PublicKey: p.key}, nil
	}
	// Imported keys and empty slots can give the same attestation error.
	return nil, piv.ErrNotFound
}
func (p *recordedPIV) GenerateKey(_ []byte, s piv.Slot, _ piv.Key) (crypto.PublicKey, error) {
	p.writes = append(p.writes, s.Key)
	p.keys[s.Key] = piv.OriginGenerated
	return p.key, nil
}
func (p *recordedPIV) VerifyPIN(string) error {
	if p.duringVerify != nil {
		p.duringVerify()
	}
	return p.verifyErr
}
func (p *recordedPIV) PrivateKey(_ piv.Slot, _ crypto.PublicKey, auth piv.KeyAuth) (crypto.PrivateKey, error) {
	p.privateCalls++
	if p.privateKey != nil {
		return p.privateKey(auth)
	}
	return nil, errors.New("unexpected private operation")
}
func (p *recordedPIV) SetManagementKey(old, next []byte) error {
	if !bytes.Equal(old, p.management) {
		return errors.New("incorrect previous management key")
	}
	p.management = bytes.Clone(next)
	return nil
}
func (p *recordedPIV) SetMetadata(_ []byte, md *piv.Metadata) error {
	p.metadataWrites++
	p.metadata = md
	return nil
}
func (p *recordedPIV) Metadata(string) (*piv.Metadata, error) { return p.metadata, nil }

type recordedBus struct {
	*RealBus
	device    *recordedPIV
	readers   []proto.YubiCardName
	agreement func() ([]byte, error)
}

func (b *recordedBus) Cards(context.Context, bool) ([]proto.YubiCardName, error) {
	return b.readers, nil
}

func (b *recordedBus) Handle(ctx context.Context, n proto.YubiCardName) (*Handle, error) {
	return b.BusBase.handle(ctx, b, n)
}

var errBusyReader = errors.New("reader in use")

func (b *recordedBus) openCard(_ context.Context, n proto.YubiCardName) (Card, error) {
	if n == "busy" {
		return nil, errBusyReader
	}
	card := &RealCard{card: b.device}
	if b.agreement != nil {
		return &recordedAgreement{Card: card, call: b.agreement}, nil
	}
	return card, nil
}

type recordedAgreement struct {
	Card
	call func() ([]byte, error)
}

func (c *recordedAgreement) SharedKey(crypto.PrivateKey, *ecdsa.PublicKey) ([]byte, error) {
	return c.call()
}

func TestIkcPIVReaders(t *testing.T) {
	d, p, id := recordedDispatch(t)
	b := d.bus.(*recordedBus)
	b.readers = []proto.YubiCardName{"busy", id.Name}
	cards, err := d.ListCards(t.Context())
	require.NoError(t, err)
	require.Equal(t, []proto.YubiCardID{id}, cards)
	mismatch := id
	mismatch.Serial++
	_, err = d.GenerateKey(t.Context(), mismatch, 0x85, proto.OwnerRole, proto.HostID{}, nil)
	require.ErrorContains(t, err, "serial number mismatch")
	require.Empty(t, p.writes)
	b.readers = []proto.YubiCardName{"busy"}
	_, err = d.ListCards(t.Context())
	require.ErrorIs(t, err, errBusyReader)
}

func recordedDispatch(t *testing.T) (*Dispatch, *recordedPIV, proto.YubiCardID) {
	t.Helper()
	k, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	require.NoError(t, err)
	p := &recordedPIV{
		serial: 7, version: piv.Version{Major: 5, Minor: 4}, key: &k.PublicKey,
		keys:  map[uint32]piv.Origin{0x82: piv.OriginGenerated, 0x83: piv.OriginImported},
		certs: map[uint32]bool{0x84: true}, metadata: &piv.Metadata{},
	}
	return &Dispatch{bus: &recordedBus{RealBus: NewRealBus(), device: p}}, p, proto.YubiCardID{Name: "pilot", Serial: 7}
}

func TestIkcPIVDiscovery(t *testing.T) {
	d, p, id := recordedDispatch(t)
	view, err := d.Explore(t.Context(), id)
	require.NoError(t, err)
	assert.Zero(t, p.metadataWrites)
	assert.Empty(t, p.writes)
	assert.Equal(t, proto.ManagementKeyState_ShouldTryPIN, view.Mks)
	require.Len(t, view.Keys, 1)
	require.Equal(t, proto.YubiSlot(0x82), view.Keys[0].Slot)
	assert.NotContains(t, view.EmptySlots, proto.YubiSlot(0x83))
	assert.NotContains(t, view.EmptySlots, proto.YubiSlot(0x84))
	require.Contains(t, view.EmptySlots, proto.YubiSlot(0x85))
}

func TestIkcPIVGeneration(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*recordedPIV)
	}{
		{"generated", func(p *recordedPIV) { p.keys[0x85] = piv.OriginGenerated }},
		{"imported", func(p *recordedPIV) { p.keys[0x85] = piv.OriginImported }},
		{"certificate only", func(p *recordedPIV) { p.certs[0x85] = true }},
		{"unsupported firmware", func(p *recordedPIV) { p.version.Minor = 2 }},
		{"ambiguous key status", func(p *recordedPIV) { p.infoErr = piv.ErrNotFound }},
		{"metadata failure", func(p *recordedPIV) { p.infoErr = errors.New("reader disconnected") }},
		{"certificate failure", func(p *recordedPIV) { p.certErr = errors.New("malformed certificate") }},
		{"confirmed empty", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d, p, id := recordedDispatch(t)
			view, err := d.Explore(t.Context(), id)
			require.NoError(t, err)
			require.Contains(t, view.EmptySlots, proto.YubiSlot(0x85))
			if tc.change != nil {
				tc.change(p)
			}
			_, err = d.GenerateKey(t.Context(), id, 0x85, proto.OwnerRole, proto.HostID{}, &GenerateKeyOpts{LockWithPIN: true})
			if tc.change != nil {
				require.Empty(t, p.writes)
				require.Error(t, err)
			} else {
				require.NoError(t, err)
				require.Equal(t, []uint32{0x85}, p.writes)
			}
		})
	}
}

func TestIkcPIVManagementRead(t *testing.T) {
	_, p, _ := recordedDispatch(t)
	c := RealCard{card: p}
	_, err := c.GetManagementKey("654321")
	require.Zero(t, p.metadataWrites)
	require.ErrorAs(t, err, new(core.KeyNotFoundError))
	stored := make([]byte, 24)
	stored[0] = 1
	p.metadata = &piv.Metadata{ManagementKey: &stored}
	mk, err := c.GetManagementKey("654321")
	require.NoError(t, err)
	require.Equal(t, stored, mk.Bytes())
	for _, size := range []int{16, 32} {
		other := make([]byte, size)
		p.metadata = &piv.Metadata{ManagementKey: &other}
		_, err = c.GetManagementKey("654321")
		require.Error(t, err)
	}
	require.Zero(t, p.metadataWrites)
}

func TestIkcPIVPair(t *testing.T) {
	for _, tc := range []struct {
		name   string
		second proto.YubiSlot
	}{
		{"same slot", 0x85},
		{"imported", 0x83},
		{"certificate only", 0x84},
		{"invalid", 0x100000086},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d, p, id := recordedDispatch(t)
			_, err := d.GenerateKeyHybrid(t.Context(), id, 0x85, tc.second, proto.OwnerRole, proto.HostID{}, &GenerateKeyOpts{LockWithPIN: true})
			require.Empty(t, p.writes, "the primary slot must remain empty when the second is unavailable")
			require.Error(t, err)
		})
	}
}

func TestIkcPIVLegacy(t *testing.T) {
	d, p, id := recordedDispatch(t)
	p.version.Minor = 2
	view, err := d.Explore(t.Context(), id)
	require.NoError(t, err)
	require.Empty(t, view.EmptySlots)
	require.Len(t, view.Keys, 1)
	require.Equal(t, proto.YubiSlot(0x82), view.Keys[0].Slot)
	require.Empty(t, p.writes)
	require.Zero(t, p.metadataWrites)
}

func unlockedRecordedKey(t *testing.T) (*Dispatch, *recordedPIV, proto.YubiCardID, *KeySuite) {
	t.Helper()
	ctx := t.Context()
	d, p, id := recordedDispatch(t)
	stored := bytes.Repeat([]byte{1}, 24)
	p.metadata = &piv.Metadata{ManagementKey: &stored}
	view, err := d.Explore(ctx, id)
	require.NoError(t, err)
	info, err := view.KeyAtSlot(0x82)
	require.NoError(t, err)
	k, err := d.Load(ctx, *info, proto.OwnerRole, proto.HostID{})
	require.NoError(t, err)
	state, err := d.InputPIN(ctx, id, "654321")
	require.NoError(t, err)
	require.Equal(t, proto.ManagementKeyState_PINRetrieved, state)
	return d, p, id, k
}

func TestIkcPIVReaderReplacement(t *testing.T) {
	ctx := t.Context()
	d, p, id, k := unlockedRecordedKey(t)

	// PC/SC can reuse a reader name for a different card. Even a card
	// advertising the same public key must not receive the previous PIN.
	p.serial++
	next := proto.YubiCardID{Name: id.Name, Serial: proto.YubiSerial(p.serial)}
	_, err := k.GenerateSelfSecret(ctx)
	assert.ErrorContains(t, err, "serial number mismatch")
	assert.Zero(t, p.privateCalls)
	_, err = k.ExportToYubiKeyInfo(ctx)
	assert.ErrorContains(t, err, "serial number mismatch")
	cached, err := d.GetManagementKey(ctx, next)
	require.NoError(t, err)
	require.Nil(t, cached)
}

func TestIkcPIVManagementSetup(t *testing.T) {
	ctx := t.Context()
	d, p, id := recordedDispatch(t)
	p.management = bytes.Clone(piv.DefaultManagementKey)
	const pin = proto.YubiPIN("654321")
	assert.NoError(t, d.ValidatePIN(ctx, id, pin, true))
	require.Equal(t, piv.DefaultManagementKey, p.management)
	require.Zero(t, p.metadataWrites)
	mk, made, err := d.SetOrGetManagementKey(ctx, id, pin)
	require.NoError(t, err)
	require.True(t, made)
	require.NotNil(t, mk)
	require.NotEqual(t, piv.DefaultManagementKey, p.management)
	require.Equal(t, p.management, mk.Bytes())
	same, made, err := d.SetOrGetManagementKey(ctx, id, pin)
	require.NoError(t, err)
	require.False(t, made)
	require.Equal(t, mk, same)
	require.Equal(t, 1, p.metadataWrites)
	// A missing record does not imply factory settings. The card must
	// authenticate the old management key before any metadata is written.
	p.metadata = &piv.Metadata{}
	_, made, err = d.SetOrGetManagementKey(ctx, id, pin)
	require.Error(t, err)
	require.False(t, made)
	require.Equal(t, mk.Bytes(), p.management)
	require.Equal(t, 1, p.metadataWrites)
}

func TestIkcPIVFailedUnlock(t *testing.T) {
	ctx := t.Context()
	d, p, id := recordedDispatch(t)
	stored := bytes.Repeat([]byte{1}, 24)
	p.metadata = &piv.Metadata{ManagementKey: &stored}
	state, err := d.InputPIN(ctx, id, "654321")
	require.NoError(t, err)
	require.Equal(t, proto.ManagementKeyState_PINRetrieved, state)
	p.verifyErr = piv.AuthErr{Retries: 2}
	_, err = d.InputPIN(ctx, id, "654320")
	require.ErrorIs(t, err, core.YubiAuthError{Retries: 2})
	cached, err := d.GetManagementKey(ctx, id)
	require.NoError(t, err)
	require.Nil(t, cached)
}

func TestIkcPIVWrappedErrors(t *testing.T) {
	d, p, id := recordedDispatch(t)
	for _, left := range []int{2, 0} {
		p.verifyErr = fmt.Errorf("verify pin: %w", fmt.Errorf("card: %w", piv.AuthErr{Retries: left}))
		_, err := d.InputPIN(t.Context(), id, "654321")
		assert.ErrorIs(t, err, core.YubiAuthError{Retries: left})
	}
	p.verifyErr = fmt.Errorf("card: %w", cardStatus(0x6982))
	_, err := d.InputPIN(t.Context(), id, "654321")
	assert.ErrorIs(t, err, core.YubiPINRequredError{})
	p.verifyErr = fmt.Errorf("card: %w", errBusyReader)
	_, err = d.InputPIN(t.Context(), id, "654321")
	assert.ErrorIs(t, err, errBusyReader)
}

// A PIV private key can defer PIN verification until Sign or ECDH.
type rejectingSigner struct {
	crypto.Signer
	wait <-chan struct{}
}

func (s rejectingSigner) Sign(io.Reader, []byte, crypto.SignerOpts) ([]byte, error) {
	<-s.wait
	return nil, fmt.Errorf("verify pin: %w", piv.AuthErr{Retries: 1})
}

func TestIkcPIVLateRejection(t *testing.T) {
	synctest.Test(t, testLateRejection)
}

func testLateRejection(t *testing.T) {
	ctx := t.Context()
	d, p, id, key := unlockedRecordedKey(t)
	finish := make(chan struct{})
	attempts := 0
	p.privateKey = func(auth piv.KeyAuth) (crypto.PrivateKey, error) {
		if auth.PIN == "" {
			return nil, fmt.Errorf("access: %w", cardStatus(0x6982))
		}
		attempts++
		return rejectingSigner{wait: finish}, nil
	}
	sign := func() <-chan error {
		done := make(chan error, 1)
		go func() {
			sig, err := key.Sign(&proto.TestLinkOuterV1{})
			assert.Nil(t, sig)
			done <- err
		}()
		synctest.Wait()
		return done
	}
	first := sign()
	// Queue a second operation before the first PIN check completes.
	second := sign()
	close(finish)
	assert.ErrorIs(t, <-first, core.YubiAuthError{Retries: 1})
	assert.ErrorIs(t, <-second, core.YubiPINRequredError{})
	cached, err := d.GetManagementKey(ctx, id)
	require.NoError(t, err)
	assert.True(t, cached == nil, "a rejected PIN left its management key available")
	assert.Equal(t, 1, attempts)
}

func TestIkcPIVChangedPIN(t *testing.T) {
	ctx := t.Context()
	seed, err := NewMockYubiSeed()
	require.NoError(t, err)
	bus, err := NewMockBusWithSeed(seed, 1)
	require.NoError(t, err)
	d := bus.Dispatch()
	cards, err := d.ListCards(ctx)
	require.NoError(t, err)
	require.Len(t, cards, 1)
	id := cards[0]
	const old, next = "654321", "654322"
	require.NoError(t, d.SetPIN(ctx, id, "", old))
	_, _, err = d.SetOrGetManagementKey(ctx, id, old)
	require.NoError(t, err)
	_, err = d.InputPIN(ctx, id, old)
	require.NoError(t, err)
	key, err := d.GenerateKey(ctx, id, 0x94, proto.OwnerRole, proto.HostID{}, &GenerateKeyOpts{LockWithPIN: true})
	require.NoError(t, err)
	before, err := key.GenerateSelfSecret(ctx)
	require.NoError(t, err)

	// An independent client changes the PIN without notifying this agent.
	other, err := NewMockBusWithSeed(seed, 1)
	require.NoError(t, err)
	require.NoError(t, other.Dispatch().SetPIN(ctx, id, old, next))
	first, err := key.GenerateSelfSecret(ctx)
	require.True(t, first == nil)
	require.ErrorIs(t, err, core.YubiAuthError{Retries: 2})
	second, err := key.GenerateSelfSecret(ctx)
	require.True(t, second == nil)
	require.ErrorIs(t, err, core.YubiPINRequredError{})
	_, err = d.InputPIN(ctx, id, next)
	require.NoError(t, err)
	after, err := key.GenerateSelfSecret(ctx)
	require.NoError(t, err)
	require.True(t, *before == *after, "the new PIN must unlock the same key")
}

func TestIkcPIVLateAgreement(t *testing.T) {
	for _, refresh := range []bool{false, true} {
		t.Run(fmt.Sprintf("new_unlock=%v", refresh), func(t *testing.T) {
			ctx := t.Context()
			d, p, id, key := unlockedRecordedKey(t)
			p.privateKey = func(auth piv.KeyAuth) (crypto.PrivateKey, error) {
				if auth.PIN == "" {
					return nil, core.YubiPINRequredError{}
				}
				return p.key, nil
			}
			calls := 0
			d.bus.(*recordedBus).agreement = func() ([]byte, error) {
				calls++
				if calls == 1 {
					if refresh {
						// Another unlock completed before the old result arrived.
						_, err := d.InputPIN(ctx, id, "654322")
						require.NoError(t, err)
					}
					return nil, core.YubiAuthError{Retries: 2}
				}
				return bytes.Repeat([]byte{1}, 32), nil
			}
			first, err := key.GenerateSelfSecret(ctx)
			require.True(t, first == nil)
			require.ErrorIs(t, err, core.YubiAuthError{Retries: 2})
			second, err := key.GenerateSelfSecret(ctx)
			if refresh {
				require.NoError(t, err)
				require.NotNil(t, second)
				require.Equal(t, 2, calls)
			} else {
				require.True(t, second == nil)
				require.ErrorIs(t, err, core.YubiPINRequredError{})
				require.Equal(t, 1, calls)
			}
		})
	}
}

func TestIkcPIVCancelDuringOpen(t *testing.T) {
	d, p, id, key := unlockedRecordedKey(t)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	p.duringSerial = cancel
	out, err := key.GenerateSelfSecret(ctx)
	require.True(t, out == nil)
	require.ErrorIs(t, err, context.Canceled)
	require.Zero(t, p.privateCalls)
	p.duringSerial = nil
	cached, err := d.GetManagementKey(t.Context(), id)
	require.NoError(t, err)
	require.NotNil(t, cached)
}

func TestIkcPIVReaderUnavailable(t *testing.T) {
	d, p, id, key := unlockedRecordedKey(t)
	// A reader failure has no PIN status. Keep the cause available
	// locally and preserve its device category across the agent socket.
	p.privateKey = func(piv.KeyAuth) (crypto.PrivateKey, error) {
		return nil, fmt.Errorf("driver: %w", errBusyReader)
	}
	out, err := key.GenerateSelfSecret(t.Context())
	require.True(t, out == nil)
	require.ErrorIs(t, err, errBusyReader)
	require.ErrorAs(t, err, new(core.YubiBusError))
	require.ErrorAs(t, core.StatusToError(core.ErrorToStatus(err)), new(core.YubiBusError))
	require.Equal(t, 1, p.privateCalls)
	cached, err := d.GetManagementKey(t.Context(), id)
	require.NoError(t, err)
	require.NotNil(t, cached)
}

func TestIkcPIVLockDuringUnlock(t *testing.T) {
	d, p, id := recordedDispatch(t)
	stored := bytes.Repeat([]byte{1}, 24)
	p.metadata = &piv.Metadata{ManagementKey: &stored}
	// Model a lock after the card receives the PIN but before it
	// returns the protected management key.
	p.duringVerify = d.ClearSecrets
	_, err := d.InputPIN(t.Context(), id, "654321")
	assert.ErrorIs(t, err, core.CanceledInputError{})
	cached, err := d.GetManagementKey(t.Context(), id)
	require.NoError(t, err)
	require.True(t, cached == nil, "an old unlock repopulated the cache")
	p.duringVerify = nil
	state, err := d.InputPIN(t.Context(), id, "654321")
	require.NoError(t, err)
	require.Equal(t, proto.ManagementKeyState_PINRetrieved, state)
}

func TestIkcPIVAddDevice(t *testing.T) {
	d, p, id := recordedDispatch(t)
	d.bus.(*recordedBus).readers = []proto.YubiCardName{id.Name}
	y := Prepper{Disp: d, Serial: id.Serial, Role: proto.OwnerRole, Slot: 0x85, PQSlot: 0x83}
	_, err := y.Run(t.Context())
	require.ErrorContains(t, err, "PQ slot")
	require.Empty(t, p.writes, "adding a device must check the imported second slot before writing the first")
}

func TestIkcPIVStalePQHint(t *testing.T) {
	ctx := t.Context()
	b, err := NewMockBus()
	require.NoError(t, err)
	d := &Dispatch{bus: b}
	cards, err := d.ListCards(ctx)
	require.NoError(t, err)
	view, err := d.Explore(ctx, cards[0])
	require.NoError(t, err)
	require.GreaterOrEqual(t, len(view.EmptySlots), 2)
	key, err := d.GenerateKeyPQ(ctx, cards[0], view.EmptySlots[0], &GenerateKeyOpts{LockWithPIN: false})
	require.NoError(t, err)
	hint, err := key.ExportToYubiSlotAndPQKey()
	require.NoError(t, err)
	stale := *hint
	stale.Slot = view.EmptySlots[1]
	loaded, err := d.LoadPQ(ctx, proto.YubiKeyInfoHybrid{Card: cards[0], PqKey: stale})
	require.NoError(t, err)
	got, err := loaded.ExportToYubiSlotAndPQKey()
	require.NoError(t, err)
	require.Equal(t, hint, got)
}
