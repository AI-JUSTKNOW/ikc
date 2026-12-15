// Copyright (c) 2025 ne43, Inc.
// Licensed under the MIT License. See LICENSE in the project root for details.

package libyubi

import (
	"bytes"
	"context"
	"crypto"
	"crypto/ecdsa"
	"crypto/rand"
	"crypto/x509"
	"errors"
	"strings"
	"sync"

	"github.com/foks-proj/go-foks/lib/core"
	proto "github.com/foks-proj/go-foks/proto/lib"
	"github.com/go-piv/piv-go/v2/piv"
)

func NewRealBus() *RealBus {
	return &RealBus{
		BusBase: newBusBase(),
	}
}

type RealBus struct {
	*BusBase
}

// Keep the physical PIV operations behind a device interface so that the
// production checks can also run against an in-memory card.
type pivDevice interface {
	Version() piv.Version
	Serial() (uint32, error)
	Close() error
	KeyInfo(piv.Slot) (piv.KeyInfo, error)
	Certificate(piv.Slot) (*x509.Certificate, error)
	Attest(piv.Slot) (*x509.Certificate, error)
	PrivateKey(piv.Slot, crypto.PublicKey, piv.KeyAuth) (crypto.PrivateKey, error)
	GenerateKey([]byte, piv.Slot, piv.Key) (crypto.PublicKey, error)
	VerifyPIN(string) error
	SetPIN(string, string) error
	SetPUK(string, string) error
	SetRetries([]byte, string, int, int) error
	Metadata(string) (*piv.Metadata, error)
	SetMetadata([]byte, *piv.Metadata) error
	SetManagementKey([]byte, []byte) error
}

type RealCard struct {
	sync.Mutex
	card   pivDevice
	serial *proto.YubiSerial
	closed bool
}

var _ Bus = (*RealBus)(nil)
var _ Card = (*RealCard)(nil)

func (h *Handle) Bus() Bus {
	return h.bus
}

func (r *RealBus) Type() BusType {
	return BusTypeReal
}

func (r *RealBus) openCard(ctx context.Context, nm proto.YubiCardName) (Card, error) {
	c, err := piv.Open(string(nm))
	if err != nil {
		return nil, core.YubiBusError{Err: err}
	}
	return &RealCard{card: c}, nil
}

func (r *RealBus) Handle(ctx context.Context, nm proto.YubiCardName) (*Handle, error) {
	return r.BusBase.handle(ctx, r, nm)
}

func (c *RealCard) Serial() (proto.YubiSerial, error) {
	c.Lock()
	defer c.Unlock()

	if c.serial != nil {
		return *c.serial, nil
	}

	tmp, err := c.card.Serial()
	if err != nil {
		return 0, core.YubiBusError{Err: err}
	}
	ptmp := proto.YubiSerial(tmp)
	c.serial = &ptmp
	return ptmp, nil
}

func (c *RealCard) PrivateKey(slot piv.Slot, pk crypto.PublicKey, auth piv.KeyAuth) (crypto.PrivateKey, error) {
	c.Lock()
	defer c.Unlock()
	priv, err := c.card.PrivateKey(slot, pk, auth)
	if err != nil {
		return nil, fixErr(err)
	}
	return priv, nil
}

func (c *RealCard) Attest(slot piv.Slot) (*x509.Certificate, error) {
	c.Lock()
	defer c.Unlock()
	return c.card.Attest(slot)
}

func (c *RealCard) Close() error {
	c.Lock()
	defer c.Unlock()
	if c.closed {
		return nil
	}
	c.closed = true
	return c.card.Close()
}

// GET METADATA distinguishes an imported key from a missing key. On
// firmware before 5.3 we can still reuse an attested key, but cannot prove
// that a slot is empty. A missing attestation alone is never enough.
func (c *RealCard) inspectSlot(slot piv.Slot) (slotInfo, error) {
	c.Lock()
	defer c.Unlock()
	return c.inspectSlotLocked(slot)
}

func (c *RealCard) inspectSlotLocked(slot piv.Slot) (slotInfo, error) {
	var unavailable slotInfo
	if canonical, ok := piv.RetiredKeyManagementSlot(slot.Key); !ok || canonical != slot {
		return unavailable, core.YubiError("invalid retired key slot")
	}
	v := c.card.Version()
	if v.Major > 5 || (v.Major == 5 && v.Minor >= 3) {
		info, err := c.card.KeyInfo(slot)
		if err != nil {
			// piv-go wraps 6A88 (missing key) separately from ErrNotFound
			// (6A82, missing data object). Require both independent answers.
			var sw interface{ Status() uint16 }
			if !errors.As(err, &sw) || sw.Status() != 0x6a88 {
				return unavailable, err
			}
			_, err = c.card.Certificate(slot)
			if errors.Is(err, piv.ErrNotFound) {
				return slotInfo{empty: true}, nil
			}
			return unavailable, err
		}
		if info.Origin != piv.OriginGenerated || info.Algorithm != piv.AlgorithmEC256 {
			return unavailable, nil
		}
	}
	cert, err := c.card.Attest(slot)
	if errors.Is(err, piv.ErrNotFound) {
		return unavailable, nil
	}
	return slotInfo{key: checkIsEC256(cert)}, err
}

func (c *RealCard) GenerateKey(mgmtKey []byte, slot piv.Slot, key piv.Key) (crypto.PublicKey, error) {
	c.Lock()
	defer c.Unlock()
	// The UI's slot list can be stale. Check the live card on the same
	// PC/SC transaction as the write, including direct calls to GenerateKey.
	info, err := c.inspectSlotLocked(slot)
	if err != nil {
		return nil, err
	}
	if !info.empty {
		return nil, core.YubiError("cannot verify that the PIV slot is empty")
	}
	return c.card.GenerateKey(mgmtKey, slot, key)
}

// The private key and the other card methods share a PIV transaction.
func (c *RealCard) sign(s crypto.Signer, digest []byte) ([]byte, error) {
	c.Lock()
	defer c.Unlock()
	sig, err := s.Sign(rand.Reader, digest, crypto.SHA256)
	return sig, fixErr(err)
}

func (c *RealCard) SharedKey(priv crypto.PrivateKey, receiver *ecdsa.PublicKey) ([]byte, error) {
	c.Lock()
	defer c.Unlock()
	xPrivEcdsa, ok := priv.(*piv.ECDSAPrivateKey)
	if !ok {
		return nil, core.YubiError("cannot access private ECDSA function")
	}
	shared, err := xPrivEcdsa.SharedKey(receiver)
	if err != nil {
		return nil, fixErr(err)
	}
	return shared, nil
}

func (b *RealBus) Cards(ctx context.Context, filter bool) ([]proto.YubiCardName, error) {
	raw, err := piv.Cards()
	if err != nil {
		return nil, core.YubiBusError{Err: err}
	}
	ret := make([]proto.YubiCardName, 0, len(raw))
	for _, r := range raw {
		if !filter || strings.Contains(strings.ToLower(r), "yubikey") {
			ret = append(ret, proto.YubiCardName(r))
		}
	}
	return ret, nil
}

func (b *RealBus) Slot(s proto.YubiSlot) (piv.Slot, error) {
	if s < SlotMin || s > SlotMax {
		return piv.Slot{}, core.YubiError("invalid slot")
	}
	ret, ok := piv.RetiredKeyManagementSlot(uint32(s))
	if !ok {
		return ret, core.YubiError("invalid slot")
	}
	return ret, nil
}

func fillDefaultPIN(pin proto.YubiPIN) proto.YubiPIN {
	if pin.IsZero() {
		return proto.YubiPIN(piv.DefaultPIN)
	}
	return pin
}

func fillDefaultPINp(pinp *proto.YubiPIN) proto.YubiPIN {
	var pin proto.YubiPIN
	if pinp != nil {
		pin = *pinp
	}
	return fillDefaultPIN(pin)
}

func fillDefaultPUKp(p *proto.YubiPUK) proto.YubiPUK {
	var puk proto.YubiPUK
	if p != nil {
		puk = *p
	}
	return fillDefaultPUK(puk)
}

func fillDefaultPUK(puk proto.YubiPUK) proto.YubiPUK {
	if puk.IsZero() {
		return proto.YubiPUK(piv.DefaultPUK)
	}
	return puk
}

func fixErr(err error) error {
	if err == nil {
		return nil
	}
	// piv-go wraps the verification failure in both a card status and
	// a description of the operation. Preserve the card's retry count.
	var ae piv.AuthErr
	if errors.As(err, &ae) {
		return core.YubiAuthError{Retries: ae.Retries}
	}
	var sw interface{ Status() uint16 }
	if errors.As(err, &sw) {
		if sw.Status() == 0x6982 {
			return core.YubiPINRequredError{}
		}
	} else if strings.Contains(err.Error(), "error 6982") {
		// Some PIV operations format the status without wrapping it.
		return core.YubiPINRequredError{}
	}
	// The underlying PC/SC error type is private to piv-go. Preserve the
	// driver cause locally and the device category across the agent RPC.
	return core.YubiBusError{Err: err}
}

func (c *RealCard) ValidatePIN(pin proto.YubiPIN) error {
	c.Lock()
	defer c.Unlock()

	err := c.card.VerifyPIN(fillDefaultPIN(pin).String())
	return fixErr(err)
}

func (c *RealCard) SetPIN(old, new proto.YubiPIN) error {
	c.Lock()
	defer c.Unlock()
	err := c.card.SetPIN(fillDefaultPIN(old).String(), new.String())
	return fixErr(err)
}

func (c *RealCard) SetPUK(old, new proto.YubiPUK) error {
	c.Lock()
	defer c.Unlock()
	err := c.card.SetPUK(fillDefaultPUK(old).String(), new.String())
	return fixErr(err)
}

func (c *RealCard) ValidatePUK(puk proto.YubiPUK) error {
	c.Lock()
	defer c.Unlock()
	puk = fillDefaultPUK(puk)
	err := c.card.SetPUK(puk.String(), puk.String())
	return fixErr(err)
}

var errUnknownManagementKey = errors.New("cannot determine the management key state without a PIN")

func (c *RealCard) HasDefaultManagementKey() (bool, error) {
	// piv-go does not expose the public default-key flag. SetMetadata is
	// a write and must never serve as a probe for the factory key.
	return false, errUnknownManagementKey
}

func isDefaultManagementKey(k *proto.YubiManagementKey) bool {
	if k == nil {
		return false
	}
	defKey := piv.DefaultManagementKey
	return bytes.Equal(k[:], defKey[:])
}

func (c *RealCard) GetManagementKey(pin proto.YubiPIN) (*proto.YubiManagementKey, error) {
	c.Lock()
	defer c.Unlock()
	return c.getManagementKeyLocked(pin)
}

func (c *RealCard) getManagementKeyLocked(pin proto.YubiPIN) (*proto.YubiManagementKey, error) {
	md, err := c.card.Metadata(pin.String())
	if err != nil {
		return nil, fixErr(err)
	}

	if md.ManagementKey == nil {
		return nil, core.KeyNotFoundError{Which: "management key"}
	}
	mk, err := ImportManagementKey(*md.ManagementKey)
	if err != nil {
		return nil, err
	}
	if mk == nil {
		return nil, core.KeyNotFoundError{Which: "management key"}
	}
	if isDefaultManagementKey(mk) {
		return nil, core.YubiDefaultManagementKeyError{}
	}
	return mk, nil
}

func (c *RealCard) SetManagementKey(
	oldp *proto.YubiManagementKey,
	new proto.YubiManagementKey,
) error {
	c.Lock()
	defer c.Unlock()
	return c.setManagementKeyLocked(oldp, new)
}

func (c *RealCard) setManagementKeyLocked(
	oldp *proto.YubiManagementKey,
	new proto.YubiManagementKey,
) error {

	var old []byte
	if oldp != nil {
		old = oldp.Bytes()
	} else {
		old = piv.DefaultManagementKey
	}

	tmp := new.Bytes()

	err := c.card.SetManagementKey(old, tmp)
	if err != nil {
		return err
	}

	err = c.card.SetMetadata(tmp, &piv.Metadata{
		ManagementKey: &tmp,
	})
	if err != nil {
		return err
	}
	return nil
}

type internalCarder interface {
	setManagementKeyLocked(oldp *proto.YubiManagementKey, new proto.YubiManagementKey) error
	getManagementKeyLocked(pin proto.YubiPIN) (*proto.YubiManagementKey, error)
}

func (c *RealCard) SetOrGetManagementKey(
	pin proto.YubiPIN,
) (*proto.YubiManagementKey, bool, error) {
	c.Lock()
	defer c.Unlock()
	return setOrGetManagementKeyLocked(c, pin)
}

func setOrGetManagementKeyLocked(
	c internalCarder, pin proto.YubiPIN,
) (*proto.YubiManagementKey, bool, error) {

	curr, err := c.getManagementKeyLocked(pin)
	if err == nil {
		return curr, false, nil
	}
	// Only the explicit setup operation may try to initialize a key.
	// With no stored record the current key is unknown. The card must
	// authenticate the factory key before accepting the change.
	if !errors.Is(err, core.YubiDefaultManagementKeyError{}) &&
		!errors.Is(err, core.KeyNotFoundError{Which: "management key"}) {
		return nil, false, err
	}

	var new proto.YubiManagementKey
	err = core.RandomFill(new[:])
	if err != nil {
		return nil, false, err
	}
	err = c.setManagementKeyLocked(nil, new)
	if err != nil {
		return nil, false, err
	}
	return &new, true, nil
}

func (c *RealCard) SetRetries(
	mk proto.YubiManagementKey,
	pinRetries,
	pukRetries int,
) error {
	c.Lock()
	defer c.Unlock()
	return c.card.SetRetries(mk.Bytes(), piv.DefaultPIN, pinRetries, pukRetries)
}

var _ Card = (*RealCard)(nil)
